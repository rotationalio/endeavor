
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
COALESCE(AVG(g.latency)::BIGINT, 0) AS avg_latency
FROM generations AS g
JOIN tasks AS t ON t.id = g.task_id
JOIN agents AS a ON a.id = t.agent_id
GROUP BY a.id, t.id
WITH NO DATA;

-- Add unique index to dashboard_summary (required for concurrent refreshing)
CREATE UNIQUE INDEX ON dashboard_summary (agent_id, task_id);

-- Refresh for the first time
CALL conditional_refresh_mv('dashboard_summary', '0 seconds'::INTERVAL);

COMMIT;
