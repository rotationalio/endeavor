-- This schema defines external integrations and MCP servers that can be used to augment
-- Horizon task execution capabilities, adding context, resources, and tools to tasks.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Integrations are the primary way to integrate external services into Endeavor.
CREATE TABLE IF NOT EXISTS integrations (
    id               BYTEA PRIMARY KEY, --FIXME: ULID?
    meta             JSONB DEFAULT NULL,
    name             VARCHAR(256) NOT NULL,
    endpoint         VARCHAR(2000) DEFAULT NULL,
    auth_type        enumify,
    credentials      BYTEA DEFAULT NULL, --FIXME: ULID?
    protocol_version VARCHAR(256) DEFAULT NULL,
    capabilities     JSONB DEFAULT NULL,
    server_info      JSONB DEFAULT NULL,
    instructions     TEXT DEFAULT NULL,
    status           enumify,
    last_refresh     TIMESTAMPTZ DEFAULT NULL,
    usage_id         BYTEA DEFAULT NULL, --FIXME: ULID?
    created          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL
);

-- MCP Prompts are prompt templates offered by MCP servers.
CREATE TABLE IF NOT EXISTS mcp_prompts (
    id             BYTEA PRIMARY KEY, --FIXME: ULID?
    integration_id BYTEA NOT NULL, --FIXME: ULID?
    meta           JSONB DEFAULT NULL,
    name           VARCHAR(256) NOT NULL,
    title          VARCHAR(256) NOT NULL,
    description    TEXT DEFAULT NULL,
    arguments      JSONB DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an integration is deleted, all of its MCP prompts are also deleted (cascade).
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP resources are file sources that an MCP server is capable of reading.
CREATE TABLE IF NOT EXISTS mcp_resources (
    id             BYTEA PRIMARY KEY, --FIXME: ULID?
    integration_id BYTEA NOT NULL, --FIXME: ULID?
    meta           JSONB DEFAULT NULL,
    description    TEXT DEFAULT NULL,
    mime_type      VARCHAR(256) NOT NULL,
    name           VARCHAR(256) NOT NULL,
    title          VARCHAR(256) NOT NULL,
    size           BIGINT NOT NULL,
    uri            VARCHAR(2000) NOT NULL,
    annotations    JSONB DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an integration is deleted, all of its MCP resources are also deleted (cascade).
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP tools are tools that an MCP server makes available for a client to call.
CREATE TABLE IF NOT EXISTS mcp_tools (
    id             BYTEA PRIMARY KEY, --FIXME: ULID?
    integration_id BYTEA NOT NULL, --FIXME: ULID?
    meta           JSONB DEFAULT NULL,
    description    TEXT DEFAULT NULL,
    name           VARCHAR(256) NOT NULL,
    title          VARCHAR(256) NOT NULL,
    input_schema   BYTEA DEFAULT NULL, --FIXME: ULID?
    output_schema  BYTEA DEFAULT NULL, --FIXME: ULID?
    annotations    JSONB DEFAULT NULL,
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an integration is deleted, all of its MCP tools are also deleted (cascade).
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE,

    -- Schemas cannot be deleted if they are associated with an MCP tool (restrict).
    FOREIGN KEY (input_schema) REFERENCES schemas(id) ON DELETE RESTRICT,
    FOREIGN KEY (output_schema) REFERENCES schemas(id) ON DELETE RESTRICT
);

-- Experiments can be associated with integrations via capabilities, which can be either
-- resources, prompts, or tools. If an integration is associated with an experiment, its
-- deletion should be restricted otherwise the experiment and its associated task
-- version cannot be executed.
CREATE TABLE IF NOT EXISTS experiment_prompts (
    experiment_id   BYTEA NOT NULL, --FIXME: ULID?
    prompt_id       BYTEA NOT NULL, --FIXME: ULID?
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an experiment is deleted, all of its MCP prompt associations are also deleted (cascade).
    -- However, if an MCP prompt is associated with an experiment, it cannot be deleted (restrict).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (prompt_id) REFERENCES mcp_prompts(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS experiment_resources (
    experiment_id   BYTEA NOT NULL, --FIXME: ULID?
    resource_id     BYTEA NOT NULL, --FIXME: ULID?
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an experiment is deleted, all of its MCP resource associations are also deleted (cascade).
    -- However, if an MCP resource is associated with an experiment, it cannot be deleted (restrict).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (resource_id) REFERENCES mcp_resources(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS experiment_tools (
    experiment_id   BYTEA NOT NULL, --FIXME: ULID?
    tool_id         BYTEA NOT NULL, --FIXME: ULID?
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an experiment is deleted, all of its MCP tool associations are also deleted (cascade).
    -- However, if an MCP tool is associated with an experiment, it cannot be deleted (restrict).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (tool_id) REFERENCES mcp_tools(id) ON DELETE RESTRICT
);

-- Task versions may be associated with specific integrations via their internal
-- capabilities. If they are, these integrations cannot be deleted.
CREATE TABLE IF NOT EXISTS task_version_integrations (
    task_version_id BYTEA NOT NULL, --FIXME: ULID?
    integration_id  BYTEA NOT NULL, --FIXME: ULID?
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When a task version is deleted, all of its integration associations are also deleted (cascade).
    -- However, if an integration is associated with a task version, it cannot be deleted (restrict).
    FOREIGN KEY (task_version_id) REFERENCES task_versions(id) ON DELETE CASCADE,
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE RESTRICT
);

-- Generic categories are used to group objects either by user specified relationships,
-- or relationships that are defined outside of Endeavor. Categories are hierarchical
-- and the parent_id column is used to create nested categories.
CREATE TABLE IF NOT EXISTS categories (
    id             BYTEA PRIMARY KEY, --FIXME: ULID?
    name           VARCHAR(256) NOT NULL,
    slug           VARCHAR(256) UNIQUE NOT NULL,
    description    TEXT DEFAULT NULL,
    parent_id      BYTEA DEFAULT NULL, --FIXME: ULID?
    created        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Integration categories are used to group integrations into logical categories.
-- These can be user specified categories, specified by the integration itself, or
-- defined by Endeavor.
CREATE TABLE IF NOT EXISTS integration_categories (
    integration_id  BYTEA NOT NULL, --FIXME: ULID?
    category_id     BYTEA NOT NULL, --FIXME: ULID?
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- When an integration is deleted, all of its category associations are also deleted (cascade).
    -- When a category is deleted, all of its integration associations are also deleted (cascade).
    -- This does not delete either the integration or the category themselves, just the associations.
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);
