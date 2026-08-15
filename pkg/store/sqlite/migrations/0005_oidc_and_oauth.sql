-- This schema defines reusable OAuth client registrations, generic OAuth grants,
-- and durable browser authorization flows shared by Endeavor nodes.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- OAuth clients store reusable issuer and client registration metadata.
CREATE TABLE IF NOT EXISTS oauth_clients (
    id                         BLOB PRIMARY KEY,
    issuer                     TEXT NOT NULL,
    client_id                  TEXT DEFAULT NULL,
    client_secret_id           BLOB DEFAULT NULL,
    registration               TEXT NOT NULL DEFAULT 'unknown',
    auth_endpoint              TEXT DEFAULT NULL,
    token_endpoint             TEXT DEFAULT NULL,
    registration_endpoint      TEXT DEFAULT NULL,
    token_endpoint_auth_method TEXT DEFAULT NULL,
    scopes                     BLOB DEFAULT NULL,
    created                    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified                   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (issuer, client_id),

    -- Client secrets remain protected while an OAuth client references them.
    FOREIGN KEY (client_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- OAuth grants bind an owner and protected resource to an OAuth client and token.
CREATE TABLE IF NOT EXISTS oauth_grants (
    id                       BLOB PRIMARY KEY,
    owner_kind               TEXT NOT NULL DEFAULT 'unknown',
    owner_id                 BLOB NOT NULL,
    oauth_client_id          BLOB NOT NULL,
    grant_type               TEXT NOT NULL DEFAULT 'unknown',
    resource                 TEXT NOT NULL,
    token_secret_id          BLOB DEFAULT NULL,
    scopes                   BLOB DEFAULT NULL,
    token_expiry             DATETIME DEFAULT NULL,
    refresh_lease_id         BLOB DEFAULT NULL,
    refresh_lease_expires_at DATETIME DEFAULT NULL,
    created                  DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified                 DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (owner_kind, owner_id, resource),

    -- OAuth client registrations remain while an OAuth grant uses them.
    FOREIGN KEY (oauth_client_id) REFERENCES oauth_clients(id) ON DELETE RESTRICT,
    -- Token secrets remain protected while an OAuth grant references them.
    FOREIGN KEY (token_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- OAuth flows store single-use authorization state durably for multi-node
-- deployments. PKCE verifier material is never returned through an API.
CREATE TABLE IF NOT EXISTS oauth_flows (
    id                       BLOB PRIMARY KEY,
    owner_kind               TEXT NOT NULL DEFAULT 'unknown',
    owner_id                 BLOB NOT NULL,
    oauth_client_id          BLOB NOT NULL,
    resource                 TEXT NOT NULL,
    flow_kind                TEXT NOT NULL DEFAULT 'unknown',
    grant_type               TEXT NOT NULL DEFAULT 'unknown',
    state_hash               BLOB DEFAULT NULL UNIQUE,
    code_verifier_secret_id  BLOB DEFAULT NULL,
    redirect_url             TEXT DEFAULT NULL,
    authorization_url        TEXT DEFAULT NULL,
    status                   TEXT NOT NULL DEFAULT 'unknown',
    error                    TEXT DEFAULT NULL,
    expires_at               DATETIME NOT NULL,
    claimed_at               DATETIME DEFAULT NULL,
    claim_expires_at         DATETIME DEFAULT NULL,
    created                  DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified                 DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Authorization flows remain tied to their reusable OAuth client registration.
    FOREIGN KEY (oauth_client_id) REFERENCES oauth_clients(id) ON DELETE RESTRICT,
    -- PKCE verifiers remain protected while an authorization flow references them.
    FOREIGN KEY (code_verifier_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- Look up an owner's recent flows efficiently for status and cancellation operations.
CREATE INDEX IF NOT EXISTS oauth_flows_owner_idx
    ON oauth_flows(owner_kind, owner_id, created);

