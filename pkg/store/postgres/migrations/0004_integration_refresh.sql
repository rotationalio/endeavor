BEGIN;

-- Add last refresh column to the integrations table.
ALTER TABLE integrations ADD COLUMN last_refresh TIMESTAMPTZ DEFAULT NULL;

COMMIT;
