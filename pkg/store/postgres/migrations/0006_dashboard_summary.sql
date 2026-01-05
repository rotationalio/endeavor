
BEGIN;

-- Add a table for refresh timestamps.
CREATE TABLE IF NOT EXISTS refresh_times (
    key         VARCHAR(255) PRIMARY KEY,
    refreshed   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add pre-aggregation materialized view for dashboard summary data which can be further aggregated for various dashboards.
CREATE MATERIALIZED VIEW IF NOT EXISTS dashboard_summary AS
SELECT
-- To get the newest N 'agents' for the Endeavor main dashboard OR to get an 'agents' dashboard summary
a.id AS agent_id,
a.name AS agent_name,
a.slug AS agent_slug,
a.created AS agent_created,
-- To get the newest N 'tasks' for an Agent dashboard OR to get an 'tasks' dashboard summary
t.id AS task_id,
t.name AS task_name,
t.slug AS task_slug,
t.created AS task_created,
-- To get the newest N 'experiments' for a Task dashboard OR to get an 'experiments' dashboard summary
e.id AS experiment_id,
e.name AS experiment_name,
e.slug AS experiment_slug,
e.created AS experiment_created,
-- Aggregated fields that can be further aggregated:
SUM(g.api_cost) AS api_cost,
SUM(g.energy_cost) AS energy_cost,
COUNT(g.id) AS generation_count, -- Replace with SUM() for further aggregations!
SUM(g.input_tokens) AS input_tokens,
SUM(g.output_tokens) AS output_tokens,
SUM(g.total_tokens) AS total_tokens,
SUM(g.latency) AS total_latency,
MIN(g.latency) AS min_latency,
MAX(g.latency) AS max_latency,
AVG(g.latency) AS avg_latency
FROM generations AS g
JOIN tasks AS t ON t.id = g.task_id
JOIN agents AS a ON a.id = t.agent_id
JOIN experiments AS e ON e.id = g.experiment_id
GROUP BY a.id, t.id, e.id
WITH DATA;

COMMIT;
