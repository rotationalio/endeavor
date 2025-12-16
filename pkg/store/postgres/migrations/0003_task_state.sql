BEGIN;

-- Add state column to the tasks table.
ALTER TABLE tasks ADD COLUMN state VARCHAR(16) NOT NULL DEFAULT 'draft';

COMMIT;