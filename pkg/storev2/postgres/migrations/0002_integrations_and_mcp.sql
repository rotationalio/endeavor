-- This schema defines external integrations and MCP servers that can be used to augment
-- Horizon task execution capabilities, adding context, resources, and tools to tasks.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Integrations are the primary way to integrate external services into Endeavor.
CREATE TABLE IF NOT EXISTS integrations (
    id               BYTEA PRIMARY KEY,
    meta             JSONB DEFAULT NULL,
    name             VARCHAR(255) NOT NULL,
    endpoint         VARCHAR(2000) DEFAULT NULL,
    auth_type        VARCHAR(16) DEFAULT NULL,
    credentials      BYTEA DEFAULT NULL,
    protocol_version VARCHAR(255) DEFAULT NULL,
    capabilities     JSONB DEFAULT NULL,
    server_info      JSONB DEFAULT NULL,
    instructions     TEXT DEFAULT NULL,
    status           VARCHAR(255) DEFAULT NULL,
    last_refresh     TIMESTAMPTZ DEFAULT NULL,
    usage_id         BYTEA DEFAULT NULL,
    created          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- MCP Prompts are prompt templates offered by MCP servers.
CREATE TABLE IF NOT EXISTS mcp_prompts (
    id             BYTEA PRIMARY KEY,
    integration_id BYTEA NOT NULL,
    meta           JSONB DEFAULT NULL,
    name           VARCHAR(255) NOT NULL,
    title          VARCHAR(255) NOT NULL,
    description    TEXT DEFAULT NULL,
    arguments      JSONB DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP resources are file sources that an MCP server is capable of reading.
CREATE TABLE IF NOT EXISTS mcp_resources (
    id             BYTEA PRIMARY KEY,
    integration_id BYTEA NOT NULL,
    meta           JSONB DEFAULT NULL,
    description    TEXT DEFAULT NULL,
    mime_type      VARCHAR(255) NOT NULL,
    name           VARCHAR(255) NOT NULL,
    title          VARCHAR(255) NOT NULL,
    size           BIGINT NOT NULL,
    uri            VARCHAR(2000) NOT NULL,
    annotations    JSONB DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP tools are tools that an MCP server makes available for a client to call.
CREATE TABLE IF NOT EXISTS mcp_tools (
    id             BYTEA PRIMARY KEY,
    integration_id BYTEA NOT NULL,
    meta           JSONB DEFAULT NULL,
    description    TEXT DEFAULT NULL,
    name           VARCHAR(255) NOT NULL,
    title          VARCHAR(255) NOT NULL,
    input_schema   BYTEA DEFAULT NULL,
    output_schema  BYTEA DEFAULT NULL,
    annotations    JSONB DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE,
    FOREIGN KEY (input_schema) REFERENCES schemas(id) ON DELETE RESTRICT,
    FOREIGN KEY (output_schema) REFERENCES schemas(id) ON DELETE RESTRICT
);

-- Experiments can be associated with integrations via capabilities, which can be either
-- resources, prompts, or tools. If an integration is associated with an experiment, its
-- deletion should be restricted otherwise the experiment and its associated task
-- version cannot be executed.
CREATE TABLE IF NOT EXISTS experiment_prompts (
    experiment_id   BYTEA NOT NULL,
    prompt_id       BYTEA NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (prompt_id) REFERENCES mcp_prompts(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS experiment_resources (
    experiment_id   BYTEA NOT NULL,
    resource_id     BYTEA NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (resource_id) REFERENCES mcp_resources(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS experiment_tools (
    experiment_id   BYTEA NOT NULL,
    tool_id         BYTEA NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (tool_id) REFERENCES mcp_tools(id) ON DELETE RESTRICT
);

-- Task versions may be associated with specific integrations via their internal
-- capabilities. If they are, these integrations cannot be deleted.
CREATE TABLE IF NOT EXISTS task_version_integrations (
    task_version_id BYTEA NOT NULL,
    integration_id  BYTEA NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE CASCADE,
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE RESTRICT
);

-- Integration categories are used to group integrations into logical categories.
-- These can be user specified categories, specified by the integration itself, or
-- defined by Endeavor.
CREATE TABLE IF NOT EXISTS integration_categories (
    id             BYTEA PRIMARY KEY,
    name           VARCHAR(255) NOT NULL,
    slug           VARCHAR(255) UNIQUE NOT NULL,
    description    TEXT DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Assign integrations to categories.
CREATE TABLE IF NOT EXISTS integration_categories (
    integration_id  BYTEA NOT NULL,
    category_id     BYTEA NOT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES integration_categories(id) ON DELETE CASCADE
);