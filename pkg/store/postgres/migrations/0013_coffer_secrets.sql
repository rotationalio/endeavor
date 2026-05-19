-- Opaque ciphertext from the [go.rtnl.ai/x/purser] library.
BEGIN;

CREATE TABLE IF NOT EXISTS coffer_secrets (
    namespace   VARCHAR(255) NOT NULL,
    id          BYTEA NOT NULL,
    ciphertext  BYTEA NOT NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (namespace, id)
);

COMMIT;
