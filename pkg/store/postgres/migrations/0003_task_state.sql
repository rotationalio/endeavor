BEGIN;

-- Add state column to the tasks table.
ALTER TABLE tasks_v1 ADD COLUMN state VARCHAR(16) NOT NULL DEFAULT 'draft';

COMMIT;