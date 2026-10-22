-- Wrap existing Horizon task snapshots in the versioned release format.
UPDATE releases
SET horizon = json_object('version', '1', 'snapshot', json(horizon))
WHERE json_valid(horizon)
  AND json_type(horizon) = 'object'
  AND json_type(horizon, '$.snapshot') IS NULL;
