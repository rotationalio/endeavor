BEGIN;

-- Add last the available capabilities column to the experiments table.
ALTER TABLE experiments_v1 ADD COLUMN available_capabilities JSONB DEFAULT NULL;

COMMIT;
