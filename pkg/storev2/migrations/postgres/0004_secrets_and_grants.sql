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
    key_id      BYTEA       PRIMARY KEY, --FIXME: ULID?
    namespace   TEXT        NOT NULL DEFAULT 'default',
    locker      VARCHAR(8)  NOT NULL,
    shibboleth  BYTEA       NOT NULL,
    retired     TIMESTAMPTZ DEFAULT NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Ensure only one non-retired key per namespace.
CREATE UNIQUE INDEX IF NOT EXISTS coffer_keys_live_namespace_idx
    ON coffer_keys(namespace) WHERE retired IS NULL;

-- Encrypted storage for secrets such as provider credentials, OAuth tokens, integration
-- credentials, and other user supplied secrets that are part of the application.
CREATE TABLE IF NOT EXISTS coffer_secrets (
    id              BYTEA PRIMARY KEY, --FIXME: ULID?
    namespace       TEXT        NOT NULL DEFAULT 'default',
    ciphertext      BYTEA NOT NULL,
    key_id          BYTEA NOT NULL, --FIXME: ULID?
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    FOREIGN KEY (key_id) REFERENCES coffer_keys(key_id) ON DELETE RESTRICT
);

-- Generic vero-backed grants allows external access to resources in the database.
-- Similar to comments and notifications, a generic foreign key is used where the
-- resource_type defines the table to perform the reference lookup using the
-- resource_id. When grants expire, they can no longer be used to access the resource.
CREATE TABLE IF NOT EXISTS grants (
    id              BYTEA PRIMARY KEY, --FIXME: ULID?
    resource_type   enumify,
    resource_id     BYTEA NOT NULL, --FIXME: ULID?
    signed_token    BYTEA NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    max_uses        INTEGER NOT NULL DEFAULT 1,
    use_count       INTEGER NOT NULL DEFAULT 0,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create index to lookup expired grants more easily for cleanup.
CREATE INDEX IF NOT EXISTS idx_grants_expires_at ON grants(expires_at);

/*
 * Foreign Key Relationships
 */

-- Associate credentials with coffer secrets.
-- When a coffer secret is deleted, all of its associated credentials are also deleted (cascade).
ALTER TABLE providers
    ADD CONSTRAINT fk_providers_credentials FOREIGN KEY (credentials) REFERENCES coffer_secrets(id) ON DELETE CASCADE;

-- When a coffer secret is deleted, all of its associated credentials are also deleted (cascade).
ALTER TABLE integrations
    ADD CONSTRAINT fk_integrations_credentials FOREIGN KEY (credentials) REFERENCES coffer_secrets(id) ON DELETE CASCADE;
