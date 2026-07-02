-- Application coffer: encrypted secrets and namespace-scoped key metadata.
BEGIN;

CREATE TABLE IF NOT EXISTS coffer_secrets_v1 (
    namespace   VARCHAR(255) NOT NULL,
    id          BYTEA NOT NULL,
    ciphertext  BYTEA NOT NULL,
    key_id      BYTEA NOT NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (namespace, id)
);

CREATE INDEX IF NOT EXISTS coffer_secrets_key_id_idx
    ON coffer_secrets_v1 (key_id, namespace, id);

CREATE TABLE IF NOT EXISTS coffer_keys_v1 (
    key_id      BYTEA       NOT NULL PRIMARY KEY,
    namespace   TEXT        NOT NULL DEFAULT '',
    locker      VARCHAR(8)  NOT NULL,
    shibboleth  BYTEA       NOT NULL,
    retired     TIMESTAMPTZ NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- This index is used to ensure that there is only one non-retired key per namespace.
CREATE UNIQUE INDEX IF NOT EXISTS coffer_keys_live_namespace_idx
    ON coffer_keys_v1 (namespace) WHERE retired IS NULL;

COMMIT;
