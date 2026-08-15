-- This schema defines reusable OAuth client registrations, generic OAuth grants,
-- and durable browser authorization flows shared by Endeavor nodes.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- OAuth clients store reusable issuer and client registration metadata.
CREATE TABLE IF NOT EXISTS oauth_clients (
    id                    UUID PRIMARY KEY,
    issuer                VARCHAR(2000) NOT NULL,
    client_id             VARCHAR(1024) DEFAULT NULL,
    client_secret_id      UUID DEFAULT NULL,
    registration          enumify NOT NULL DEFAULT 'unknown'::enumify,
    auth_endpoint         VARCHAR(2000) DEFAULT NULL,
    token_endpoint        VARCHAR(2000) DEFAULT NULL,
    registration_endpoint    VARCHAR(2000) DEFAULT NULL,
    token_endpoint_auth_method VARCHAR(1024) DEFAULT NULL,
    scopes                   JSONB DEFAULT NULL,
    created                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (issuer, client_id)
);

-- OAuth grants bind an owner and protected resource to an OAuth client and token.
CREATE TABLE IF NOT EXISTS oauth_grants (
    id                       UUID PRIMARY KEY,
    owner_kind               enumify NOT NULL DEFAULT 'unknown'::enumify,
    owner_id                 UUID NOT NULL,
    oauth_client_id          UUID NOT NULL,
    grant_type               VARCHAR(255) NOT NULL DEFAULT 'unknown',
    resource                 VARCHAR(2000) NOT NULL,
    token_secret_id          UUID DEFAULT NULL,
    scopes                   JSONB DEFAULT NULL,
    token_expiry             TIMESTAMPTZ DEFAULT NULL,
    refresh_lease_id         UUID DEFAULT NULL,
    refresh_lease_expires_at TIMESTAMPTZ DEFAULT NULL,
    created                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (owner_kind, owner_id, resource)
);

-- OAuth flows store single-use authorization state durably for multi-node
-- deployments. PKCE verifier material is never returned through an API.
CREATE TABLE IF NOT EXISTS oauth_flows (
    id                       UUID PRIMARY KEY,
    owner_kind               enumify NOT NULL DEFAULT 'unknown'::enumify,
    owner_id                 UUID NOT NULL,
    oauth_client_id          UUID NOT NULL,
    resource                 VARCHAR(2000) NOT NULL,
    flow_kind                VARCHAR(32) NOT NULL DEFAULT 'unknown',
    grant_type               VARCHAR(255) NOT NULL DEFAULT 'unknown',
    state_hash               BYTEA DEFAULT NULL UNIQUE,
    code_verifier_secret_id  UUID DEFAULT NULL,
    redirect_url             VARCHAR(2000) DEFAULT NULL,
    authorization_url        TEXT DEFAULT NULL,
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

-- Client secrets remain protected from deletion while an OAuth client references them.
ALTER TABLE oauth_clients
    ADD CONSTRAINT fk_oauth_clients_secret FOREIGN KEY (client_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT;

-- OAuth client registrations remain while an OAuth grant uses them.
ALTER TABLE oauth_grants
    ADD CONSTRAINT fk_oauth_grants_oauth_client FOREIGN KEY (oauth_client_id) REFERENCES oauth_clients(id) ON DELETE RESTRICT;

-- Token secrets remain protected while an OAuth grant references them.
ALTER TABLE oauth_grants
    ADD CONSTRAINT fk_oauth_grants_token_secret FOREIGN KEY (token_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT;

-- Authorization flows remain tied to their reusable OAuth client registration.
ALTER TABLE oauth_flows
    ADD CONSTRAINT fk_oauth_flows_oauth_client FOREIGN KEY (oauth_client_id) REFERENCES oauth_clients(id) ON DELETE RESTRICT;

-- PKCE verifiers remain protected while an authorization flow references them.
ALTER TABLE oauth_flows
    ADD CONSTRAINT fk_oauth_flows_code_verifier_secret FOREIGN KEY (code_verifier_secret_id) REFERENCES coffer_secrets(id) ON DELETE RESTRICT;
