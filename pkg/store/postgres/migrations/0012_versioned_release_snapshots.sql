-- Wrap existing Horizon task snapshots in the versioned release format.
UPDATE releases
SET horizon = jsonb_build_object('version', '1', 'snapshot', horizon)
WHERE jsonb_typeof(horizon) = 'object'
  AND NOT (horizon ? 'snapshot');
