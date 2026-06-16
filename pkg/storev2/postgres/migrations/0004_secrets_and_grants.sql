-- This schema defines secrets using the go.rtnl.ai/coffer library. Secrets are
-- stored as encrypted rows in the database and can only be accessed using keys. The
-- database also provides light weight key management to ensure that keys can be easily
-- identified and fetched from secrets storage.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Encrypted storage for secrets such as provider credentials, OAuth tokens, integration
-- credentials, and other user supplied secrets that are part of the application.
CREATE TABLE IF NOT EXISTS coffer_secrets (
    id              UUID NOT NULL,
    namespace       VARCHAR(256) NOT NULL,
    ciphertext      BYTEA NOT NULL,
    key_id          UUID NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (namespace, id)
);

-- Allow efficient lookups of secrets by key ID, secret ID, and namespace.
CREATE INDEX IF NOT EXISTS coffer_secrets_key_id_idx
    ON coffer_secrets(key_id, id, namespace);

-- Key management table is used to identify and fetch keys from secrets storage.
-- There are no foreign key relationships so that keys can be retired without affecting
-- secrets stored in the coffer_secrets table.
CREATE TABLE IF NOT EXISTS coffer_keys (
    key_id      UUID       NOT NULL PRIMARY KEY,
    namespace   TEXT        NOT NULL DEFAULT 'default',
    locker      VARCHAR(8)  NOT NULL,
    shibboleth  BYTEA       NOT NULL,
    retired     TIMESTAMPTZ DEFAULT NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Ensure only one non-retired key per namespace.
CREATE UNIQUE INDEX IF NOT EXISTS coffer_keys_live_namespace_idx
    ON coffer_keys(namespace) WHERE retired IS NULL;

-- Generic vero-backed grants allows external access to resources in the database.
-- Similar to comments and notifications, a generic foreign key is used where the
-- resource_type defines the table to perform the reference lookup using the
-- resource_id. When grants expire, they can no longer be used to access the resource.
CREATE TABLE IF NOT EXISTS grants (
    id              UUID PRIMARY KEY,
    resource_type   enumify,
    resource_id     UUID NOT NULL,
    signed_token    BYTEA NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    max_uses        INT NOT NULL DEFAULT 1,
    use_count       INT NOT NULL DEFAULT 0,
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