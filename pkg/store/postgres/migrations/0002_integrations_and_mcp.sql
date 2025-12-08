-- Schema for integrations and MCP prompts, resources, and tools.
BEGIN;

-- Integrations are the primary way to integrate external services into Endeavor.
CREATE TABLE IF NOT EXISTS integrations (
    id               BYTEA PRIMARY KEY,
    meta             JSONB DEFAULT '{}'::JSONB,
    name             VARCHAR(255) NOT NULL,
    endpoint         VARCHAR(2000) DEFAULT NULL,
    category         VARCHAR(255) DEFAULT NULL,
    protocol_version VARCHAR(255) DEFAULT NULL,
    capabilities     JSONB DEFAULT '{}'::JSONB,
    server_info      JSONB DEFAULT '{}'::JSONB,
    instructions     TEXT DEFAULT NULL,
    status           VARCHAR(255) DEFAULT NULL,
    last_refresh     TIMESTAMPTZ NOT NULL DEFAULT NULL,
    created          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- MCP Prompts are prompt templates offered by MCP servers.
CREATE TABLE IF NOT EXISTS mcp_prompts (
    id             BYTEA PRIMARY KEY,
    integration_id BYTEA NOT NULL,
    meta           JSONB DEFAULT '{}'::JSONB,
    name           VARCHAR(255) NOT NULL,
    title          VARCHAR(255) NOT NULL,
    description    TEXT DEFAULT NULL,
    arguments      JSONB DEFAULT '{}'::JSONB,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP resources are file sources that an MCP server is capable of reading.
CREATE TABLE IF NOT EXISTS mcp_resources (
    id             BYTEA PRIMARY KEY,
    integration_id BYTEA NOT NULL,
    meta           JSONB DEFAULT '{}'::JSONB,
    description    TEXT DEFAULT NULL,
    mime_type      VARCHAR(255) NOT NULL,
    name           VARCHAR(255) NOT NULL,
    size           BIGINT NOT NULL,
    title          VARCHAR(255) NOT NULL,
    uri            VARCHAR(2000) NOT NULL,
    annotations    JSONB DEFAULT '{}'::JSONB,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP tools are tools that an MCP server makes available for a client to call.

CREATE TABLE IF NOT EXISTS mcp_tools (
    id             BYTEA PRIMARY KEY,
    integration_id BYTEA NOT NULL,
    meta           JSONB DEFAULT '{}'::JSONB,
    description    TEXT DEFAULT NULL,
    name           VARCHAR(255) NOT NULL,
    title          VARCHAR(255) NOT NULL,
    input_schema   JSONB DEFAULT '{}'::JSONB,
    output_schema  JSONB DEFAULT '{}'::JSONB,
    annotations    JSONB DEFAULT '{}'::JSONB,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

COMMIT;
