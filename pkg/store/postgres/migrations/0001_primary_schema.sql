-- Primary schema for Endeavor's relational data storage.
BEGIN;

/*
 * Entities and Relationships
 */

-- Agents are the primary container for most Endeavor objects and can be thought of as
-- a project or namespace for tasks, workflows, environments, etc.
CREATE TABLE IF NOT EXISTS agents (
    id          BYTEA PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

/*
 * Automatically update modified timestamps
 */

-- Trigger function to set the modified timestamp on update
CREATE OR REPLACE FUNCTION trigger_set_modified_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.modified = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Agents modified timestamp trigger
CREATE TRIGGER set_agents_modified
BEFORE UPDATE ON agents
FOR EACH ROW
EXECUTE PROCEDURE trigger_set_modified_timestamp();

COMMIT;