-- Migrations for Endeavor data storage.
-- These migrations target an postgresqsl database. The migrations table allows a
-- booting node to determine which version its schema is at so that it can quickly make
-- changes to its data store when the node starts or during runtime.
BEGIN;

-- The migrations table stores the migrations applied to arrive at the current schema
-- of the database. The application checks this table for the version the db is at and
-- applies any later migrations as needed.
CREATE TABLE IF NOT EXISTS migrations (
    id      SERIAL PRIMARY KEY,
    name    VARCHAR(255) NOT NULL,
    version VARCHAR(32) UNIQUE NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;