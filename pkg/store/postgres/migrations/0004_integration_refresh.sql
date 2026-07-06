BEGIN;

-- Add last refresh column to the integrations table.
ALTER TABLE integrations_v1 ADD COLUMN last_refresh TIMESTAMPTZ DEFAULT NULL;

COMMIT;
