-- Add computed metrics to the metrics table
BEGIN;

ALTER TABLE metrics ADD COLUMN IF NOT EXISTS computation VARCHAR(16);

COMMIT;