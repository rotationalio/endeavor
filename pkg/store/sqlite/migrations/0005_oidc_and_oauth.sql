-- This schema defines reusable OIDC client registrations, OAuth grants owned by
-- integrations, and durable browser authorization flows shared by Endeavor nodes.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- OIDC clients store reusable issuer and client registration metadata.
CREATE TABLE IF NOT EXISTS oidc_clients (
    id                    BLOB PRIMARY KEY,
    issuer                TEXT NOT NULL,
    client_id             TEXT DEFAULT NULL,
    client_secret_id      BLOB DEFAULT NULL,
    registration          TEXT NOT NULL DEFAULT 'unknown',
    auth_endpoint         TEXT DEFAULT NULL,
    token_endpoint        TEXT DEFAULT NULL,
    registration_endpoint TEXT DEFAULT NULL,
    scopes                BLOB DEFAULT NULL,
    created               DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified              DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (issuer, client_id),

    -- Client secrets remain protected while an OIDC client references them.
    FOREIGN KEY (client_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- Integration clients bind an integration to an OIDC client and token grant.
CREATE TABLE IF NOT EXISTS integration_clients (
    id                       BLOB PRIMARY KEY,
    integration_id           BLOB NOT NULL,
    oidc_client_id           BLOB NOT NULL,
    resource                 TEXT NOT NULL,
    token_secret_id          BLOB DEFAULT NULL,
    scopes                   BLOB DEFAULT NULL,
    token_expiry             DATETIME DEFAULT NULL,
    refresh_lease_id         BLOB DEFAULT NULL,
    refresh_lease_expires_at DATETIME DEFAULT NULL,
    created                  DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified                 DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (integration_id, resource),

    -- An integration client is removed with its integration.
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE,
    -- OIDC registrations remain while an integration client uses them.
    FOREIGN KEY (oidc_client_id) REFERENCES oidc_clients(id) ON DELETE RESTRICT,
    -- Token secrets remain protected while an integration client references them.
    FOREIGN KEY (token_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- OAuth flows store single-use authorization state durably for multi-node
-- deployments. PKCE verifier material is never returned through an API.
CREATE TABLE IF NOT EXISTS oauth_flows (
    id                       BLOB PRIMARY KEY,
    owner_kind               TEXT NOT NULL DEFAULT 'unknown',
    owner_id                 BLOB NOT NULL,
    oidc_client_id           BLOB NOT NULL,
    resource                 TEXT NOT NULL,
    state_hash               BLOB NOT NULL UNIQUE,
    code_verifier_ciphertext BLOB NOT NULL,
    redirect_url             TEXT NOT NULL,
    authorization_url        TEXT NOT NULL,
    status                   TEXT NOT NULL DEFAULT 'unknown',
    error                    TEXT DEFAULT NULL,
    expires_at               DATETIME NOT NULL,
    claimed_at               DATETIME DEFAULT NULL,
    claim_expires_at         DATETIME DEFAULT NULL,
    created                  DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified                 DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Authorization flows remain tied to their reusable OIDC registration.
    FOREIGN KEY (oidc_client_id) REFERENCES oidc_clients(id) ON DELETE RESTRICT
);

-- Look up an owner's recent flows efficiently for status and cancellation operations.
CREATE INDEX IF NOT EXISTS oauth_flows_owner_idx
    ON oauth_flows(owner_kind, owner_id, created);

