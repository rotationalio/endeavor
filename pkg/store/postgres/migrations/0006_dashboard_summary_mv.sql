
BEGIN;

-- Add materialized view for dashboard summary data that can be further aggregated for various dashboards
CREATE MATERIALIZED VIEW IF NOT EXISTS dashboard_summary_v1 AS
SELECT
a.id AS agent_id,
t.id AS task_id,
e.id AS experiment_id,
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
FROM generations_v1 AS g
JOIN tasks_v1 AS t ON t.id = g.task_id
JOIN agents_v1 AS a ON a.id = t.agent_id
JOIN experiments_v1 AS e ON e.id = g.experiment_id
GROUP BY a.id, t.id, e.id
WITH DATA;

-- Add unique index with all of the 'GROUP BY' columns to dashboard_summary_v1 that is required for refreshing with 'CONCURRENTLY'
CREATE UNIQUE INDEX ON dashboard_summary_v1 (agent_id, task_id, experiment_id);

COMMIT;
