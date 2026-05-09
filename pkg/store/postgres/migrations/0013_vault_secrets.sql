-- Application secrets vault (opaque ciphertext managed by go.rtnl.ai/x/vault).
BEGIN;

CREATE TABLE IF NOT EXISTS vault_secrets (
    namespace   VARCHAR(255) NOT NULL,
    id          BYTEA NOT NULL,
    ciphertext  BYTEA NOT NULL,
    created     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (namespace, id)
);

COMMIT;
