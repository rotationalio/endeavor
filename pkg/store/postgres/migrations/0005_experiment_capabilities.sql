BEGIN;

-- Add last the available capabilities column to the experiments table.
ALTER TABLE experiments ADD COLUMN available_capabilities JSONB DEFAULT NULL;

COMMIT;
