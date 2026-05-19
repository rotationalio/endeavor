-- Application coffer: encrypted secrets + key derivation metadata.
BEGIN;

CREATE TABLE IF NOT EXISTS coffer_secrets (
    namespace   VARCHAR(255) NOT NULL,
    id          BYTEA NOT NULL,
    ciphertext  BYTEA NOT NULL,
    key_id      BYTEA NOT NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (namespace, id)
);

CREATE INDEX IF NOT EXISTS coffer_secrets_key_id_idx
    ON coffer_secrets (key_id, namespace, id);

CREATE TABLE IF NOT EXISTS coffer_keys (
    generation      INTEGER     NOT NULL,
    locker          VARCHAR(8)  NOT NULL,
    key_id          BYTEA       NOT NULL UNIQUE,
    salt            BYTEA       NOT NULL,
    derive_params   JSONB       NOT NULL,
    retired         TIMESTAMPTZ NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (generation)
);

COMMIT;
