
BEGIN;

-- Add materialized view for dashboard summary data that can be further aggregated for various dashboards.
CREATE MATERIALIZED VIEW IF NOT EXISTS dashboard_summary AS
SELECT
a.id AS agent_id,
t.id AS task_id,
COALESCE(SUM(g.api_cost), 0) AS api_cost,
COALESCE(SUM(g.energy_cost), 0) AS energy_cost,
COALESCE(COUNT(g.id), 0) AS generation_count,
COALESCE(SUM(g.input_tokens), 0) AS input_tokens,
COALESCE(SUM(g.output_tokens), 0) AS output_tokens,
COALESCE(SUM(g.total_tokens), 0) AS total_tokens,
COALESCE(SUM(g.latency), 0) AS total_latency,
COALESCE(MIN(g.latency), 0) AS min_latency,
COALESCE(MAX(g.latency), 0) AS max_latency,
COALESCE(AVG(g.latency)::INT, 0) AS avg_latency
FROM generations AS g
JOIN tasks AS t ON t.id = g.task_id
JOIN agents AS a ON a.id = t.agent_id
GROUP BY a.id, t.id
WITH DATA;

-- Add unique index to dashboard_summary (required for concurrent refreshing)
CREATE UNIQUE INDEX ON dashboard_summary (agent_id, task_id);

-- Add a table for materialized view refresh timestamps.
CREATE TABLE IF NOT EXISTS mv_refresh_times (
    view_name         VARCHAR(255) PRIMARY KEY,
    refreshed   TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Add a stored procedure to refresh a materialized view based on an interval.
-- Example: `CALL conditional_refresh_mv('your_materialized_view_name', '1 hour'::INTERVAL);`
CREATE OR REPLACE PROCEDURE conditional_refresh_mv(
    mv_name TEXT,
    refresh_interval INTERVAL
)
LANGUAGE plpgsql
AS $$
DECLARE
    mv_row_count INTEGER;
    last_refresh TIMESTAMP WITH TIME ZONE;
BEGIN
    -- Get the last refresh time from the 'mv_refresh_times' table
    SELECT refreshed INTO last_refresh
    FROM mv_refresh_times
    WHERE view_name = mv_name;

    -- Check if the last refresh time is older than the interval
    IF last_refresh IS NULL OR last_refresh < NOW() - refresh_interval THEN
        -- Check if the materialized view is populated
        EXECUTE 'SELECT COUNT(*) FROM ' || quote_ident(mv_name) INTO mv_row_count;

        -- Execute the refresh command
        IF mv_row_count = 0 THEN
            EXECUTE 'REFRESH MATERIALIZED VIEW ' || quote_ident(mv_name);
        ELSE
            EXECUTE 'REFRESH MATERIALIZED VIEW CONCURRENTLY ' || quote_ident(mv_name);
        END IF;

        -- Update the last refresh time in the control table
        UPDATE mv_refresh_times
        SET refreshed = NOW()
        WHERE view_name = mv_name;
    END IF;
END;
$$;

-- Refresh the view using the conditional refresh procedure.
CALL conditional_refresh_mv('dashboard_summary', '0 SECONDS'::INTERVAL);

COMMIT;
