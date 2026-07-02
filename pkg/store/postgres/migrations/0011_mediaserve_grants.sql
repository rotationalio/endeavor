-- Generic Vero-backed grants: kind selects how resource_id is interpreted.
BEGIN;

CREATE TABLE IF NOT EXISTS grants_v1 (
    id              BYTEA PRIMARY KEY,
    kind            VARCHAR(16) NOT NULL,
    resource_id     BYTEA NOT NULL,
    signed_token    BYTEA NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    max_uses        INT NOT NULL DEFAULT 1,
    use_count       INT NOT NULL DEFAULT 0,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_grants_expires_at ON grants_v1 (expires_at);

COMMIT;
