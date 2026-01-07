
BEGIN;

-- Add a table for materialized view refresh timestamps.
CREATE TABLE IF NOT EXISTS mv_refresh_times (
    view_name   VARCHAR(255) PRIMARY KEY,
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
    last_refresh TIMESTAMP WITH TIME ZONE;
BEGIN
    -- Get the last refresh time from the 'mv_refresh_times' table
    SELECT refreshed INTO last_refresh
    FROM mv_refresh_times
    WHERE view_name = mv_name;

    -- Check if the last refresh time is older than the interval
    IF last_refresh IS NULL OR last_refresh <= NOW() - refresh_interval THEN
        -- Refresh the view
        BEGIN
            EXECUTE 'REFRESH MATERIALIZED VIEW CONCURRENTLY ' || quote_ident(mv_name);
        EXCEPTION
            WHEN OTHERS THEN
                -- If concurrent refresh fails attempt normal refresh
                EXECUTE 'REFRESH MATERIALIZED VIEW ' || quote_ident(mv_name);
        END;

        -- Update the last refresh time
        BEGIN
            INSERT INTO mv_refresh_times (view_name, refreshed)
            VALUES (mv_name, NOW())
            ON CONFLICT (view_name)
            DO UPDATE SET refreshed = EXCLUDED.refreshed;
        END;
    END IF;
END;
$$;

COMMIT;
