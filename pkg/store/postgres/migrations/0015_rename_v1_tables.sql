-- Rename historical v1 tables/views to *_v1 names expected by the current v1 runtime.
BEGIN;

ALTER TABLE IF EXISTS migrations RENAME TO migrations_v1;
ALTER TABLE IF EXISTS users RENAME TO users_v1;
ALTER TABLE IF EXISTS llms RENAME TO llms_v1;
ALTER TABLE IF EXISTS agents RENAME TO agents_v1;
ALTER TABLE IF EXISTS business_aligned_objectives RENAME TO business_aligned_objectives_v1;
ALTER TABLE IF EXISTS tasks RENAME TO tasks_v1;
ALTER TABLE IF EXISTS metrics RENAME TO metrics_v1;
ALTER TABLE IF EXISTS testcases RENAME TO testcases_v1;
ALTER TABLE IF EXISTS experiments RENAME TO experiments_v1;
ALTER TABLE IF EXISTS experiment_runs RENAME TO experiment_runs_v1;
ALTER TABLE IF EXISTS experiment_run_tasks RENAME TO experiment_run_tasks_v1;
ALTER TABLE IF EXISTS generations RENAME TO generations_v1;
ALTER TABLE IF EXISTS reviews RENAME TO reviews_v1;
ALTER TABLE IF EXISTS feedback RENAME TO feedback_v1;
ALTER TABLE IF EXISTS integrations RENAME TO integrations_v1;
ALTER TABLE IF EXISTS mcp_prompts RENAME TO mcp_prompts_v1;
ALTER TABLE IF EXISTS mcp_resources RENAME TO mcp_resources_v1;
ALTER TABLE IF EXISTS mcp_tools RENAME TO mcp_tools_v1;
ALTER TABLE IF EXISTS comments RENAME TO comments_v1;
ALTER TABLE IF EXISTS media RENAME TO media_v1;
ALTER TABLE IF EXISTS notifications RENAME TO notifications_v1;
ALTER TABLE IF EXISTS grants RENAME TO grants_v1;
ALTER TABLE IF EXISTS coffer_secrets RENAME TO coffer_secrets_v1;
ALTER TABLE IF EXISTS coffer_keys RENAME TO coffer_keys_v1;

ALTER MATERIALIZED VIEW IF EXISTS dashboard_summary RENAME TO dashboard_summary_v1;

COMMIT;
