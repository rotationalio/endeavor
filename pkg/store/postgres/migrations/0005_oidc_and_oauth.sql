-- This schema defines reusable OIDC client registrations, OAuth grants owned by
-- integrations, and durable browser authorization flows shared by Endeavor nodes.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- OIDC clients store reusable issuer and client registration metadata.
CREATE TABLE IF NOT EXISTS oidc_clients (
    id                    UUID PRIMARY KEY,
    issuer                VARCHAR(2000) NOT NULL,
    client_id             VARCHAR(1024) DEFAULT NULL,
    client_secret_id      UUID DEFAULT NULL,
    registration          enumify NOT NULL DEFAULT 'unknown'::enumify,
    auth_endpoint         VARCHAR(2000) DEFAULT NULL,
    token_endpoint        VARCHAR(2000) DEFAULT NULL,
    registration_endpoint VARCHAR(2000) DEFAULT NULL,
    scopes                JSONB DEFAULT NULL,
    created               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (issuer, client_id)
);

-- Integration clients bind an integration to an OIDC client and token grant.
CREATE TABLE IF NOT EXISTS integration_clients (
    id                       UUID PRIMARY KEY,
    integration_id           UUID NOT NULL,
    oidc_client_id           UUID NOT NULL,
    resource                 VARCHAR(2000) NOT NULL,
    token_secret_id          UUID DEFAULT NULL,
    scopes                   JSONB DEFAULT NULL,
    token_expiry             TIMESTAMPTZ DEFAULT NULL,
    refresh_lease_id         UUID DEFAULT NULL,
    refresh_lease_expires_at TIMESTAMPTZ DEFAULT NULL,
    created                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (integration_id, resource)
);

-- OAuth flows store single-use authorization state durably for multi-node
-- deployments. PKCE verifier material is never returned through an API.
CREATE TABLE IF NOT EXISTS oauth_flows (
    id                       UUID PRIMARY KEY,
    owner_kind               enumify NOT NULL DEFAULT 'unknown'::enumify,
    owner_id                 UUID NOT NULL,
    oidc_client_id           UUID NOT NULL,
    resource                 VARCHAR(2000) NOT NULL,
    state_hash               BYTEA NOT NULL UNIQUE,
    code_verifier_ciphertext BYTEA NOT NULL,
    redirect_url             VARCHAR(2000) NOT NULL,
    authorization_url        TEXT NOT NULL,
    status                   enumify NOT NULL DEFAULT 'unknown'::enumify,
    error                    TEXT DEFAULT NULL,
    expires_at               TIMESTAMPTZ NOT NULL,
    claimed_at               TIMESTAMPTZ DEFAULT NULL,
    claim_expires_at         TIMESTAMPTZ DEFAULT NULL,
    created                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified                 TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Look up an owner's recent flows efficiently for status and cancellation operations.
CREATE INDEX IF NOT EXISTS oauth_flows_owner_idx
    ON oauth_flows(owner_kind, owner_id, created);

/*
 * Foreign Key Relationships
 */

-- Client secrets remain protected from deletion while an OIDC client references them.
ALTER TABLE oidc_clients
    ADD CONSTRAINT fk_oidc_clients_secret FOREIGN KEY (client_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT;

-- An integration client is removed with its integration.
ALTER TABLE integration_clients
    ADD CONSTRAINT fk_integration_clients_integration FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE;

-- OIDC registrations remain while an integration client uses them.
ALTER TABLE integration_clients
    ADD CONSTRAINT fk_integration_clients_oidc_client FOREIGN KEY (oidc_client_id) REFERENCES oidc_clients(id) ON DELETE RESTRICT;

-- Token secrets remain protected while an integration client references them.
ALTER TABLE integration_clients
    ADD CONSTRAINT fk_integration_clients_token_secret FOREIGN KEY (token_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT;

-- Authorization flows remain tied to their reusable OIDC registration.
ALTER TABLE oauth_flows
    ADD CONSTRAINT fk_oauth_flows_oidc_client FOREIGN KEY (oidc_client_id) REFERENCES oidc_clients(id) ON DELETE RESTRICT;
