-- Track per-generation inference and tool counters and aggregate tool calls.
ALTER TABLE generations ADD COLUMN invocations BIGINT DEFAULT NULL;
ALTER TABLE generations ADD COLUMN tool_calls BIGINT DEFAULT NULL;
