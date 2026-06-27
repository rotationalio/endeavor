-- This schema defines secrets using the go.rtnl.ai/coffer library. Secrets are
-- stored as encrypted rows in the database and can only be accessed using keys. The
-- database also provides light weight key management to ensure that keys can be easily
-- identified and fetched from secrets storage.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Key management table is used to identify and fetch keys from secrets storage.
-- There are no foreign key relationships so that keys can be retired without affecting
-- secrets stored in the coffer_secrets table.
CREATE TABLE IF NOT EXISTS coffer_keys (
    -- key_id is usually a public key fingerprint, so we use BLOB not UUID.
    key_id      BLOB        NOT NULL PRIMARY KEY,
    namespace   TEXT        NOT NULL DEFAULT '', -- coffer treats empty string as default NS
    locker      TEXT        NOT NULL,
    shibboleth  BLOB        NOT NULL,
    active      BOOLEAN     NOT NULL DEFAULT FALSE,
    retired     DATETIME DEFAULT NULL,
    created     DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Ensure only one active, unretired key per namespace.
CREATE UNIQUE INDEX IF NOT EXISTS coffer_keys_live_namespace_idx
    ON coffer_keys(namespace) WHERE active = TRUE AND retired IS NULL;

-- Encrypted storage for secrets such as provider credentials, OAuth tokens, integration
-- credentials, and other user supplied secrets that are part of the application.
CREATE TABLE IF NOT EXISTS coffer_secrets (
    id              BLOB PRIMARY KEY,
    namespace       TEXT NOT NULL DEFAULT '', -- coffer treats empty string as default NS
    ciphertext      BLOB NOT NULL,
    -- key_id is usually a public key fingerprint, so we use BLOB not UUID.
    key_id          BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Do not allow deleting a key that is still in use by a secret.
    FOREIGN KEY (key_id) REFERENCES coffer_keys(key_id) ON DELETE RESTRICT
);

-- Generic vero-backed grants allows external access to resources in the database.
-- Similar to comments and notifications, a generic foreign key is used where the
-- resource_type defines the table to perform the reference lookup using the
-- resource_id. When grants expire, they can no longer be used to access the resource.
CREATE TABLE IF NOT EXISTS grants (
    id              BLOB PRIMARY KEY,
    resource_type   TEXT,
    resource_id     BLOB NOT NULL,
    signed_token    BLOB NOT NULL,
    expires_at      DATETIME NOT NULL,
    max_uses        INTEGER NOT NULL DEFAULT 1,
    use_count       INTEGER NOT NULL DEFAULT 0,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Create index to lookup expired grants more easily for cleanup.
CREATE INDEX IF NOT EXISTS idx_grants_expires_at ON grants(expires_at);
