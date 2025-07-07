-- Migrations for the Endeavor SQLite store.
BEGIN;

-- The migrations table keeps track of applied migrations in order to determine which
-- migrations need to be applied when the Endeavor server starts.
CREATE TABLE IF NOT EXISTS migrations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    created DATETIME DEFAULT CURRENT_TIMESTAMP
);

COMMIT;