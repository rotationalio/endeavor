-- This schema defines external integrations and MCP servers that can be used to augment
-- Horizon task execution capabilities, adding context, resources, and tools to tasks.

/*
 * Table Definitions and Entities
 * Tables are defined in a logical order of data dependencies.
 */

-- Integrations are the primary way to integrate external services into Endeavor.
CREATE TABLE IF NOT EXISTS integrations (
    id               BLOB PRIMARY KEY,
    meta             BLOB DEFAULT NULL,
    name             TEXT NOT NULL,
    endpoint         TEXT DEFAULT NULL,
    auth_type        TEXT,
    credentials      BLOB DEFAULT NULL,
    protocol_version TEXT DEFAULT NULL,
    capabilities     BLOB DEFAULT NULL,
    server_info      BLOB DEFAULT NULL,
    instructions     TEXT DEFAULT NULL,
    status           TEXT,
    last_refresh     DATETIME DEFAULT NULL,
    usage_id         BLOB DEFAULT NULL,
    created          DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),

    -- Usage is a cached computation and when it is recomputed it is deleted and set to null.
    FOREIGN KEY (usage_id) REFERENCES usage(id) ON DELETE SET NULL,
    FOREIGN KEY (credentials) REFERENCES coffer_secrets(id) ON DELETE RESTRICT
);

-- MCP Prompts are prompt templates offered by MCP servers.
CREATE TABLE IF NOT EXISTS mcp_prompts (
    id             BLOB PRIMARY KEY,
    integration_id BLOB NOT NULL,
    meta           BLOB DEFAULT NULL,
    name           TEXT NOT NULL,
    title          TEXT NOT NULL,
    description    TEXT DEFAULT NULL,
    arguments      BLOB DEFAULT NULL,
    created        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified       DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    is_deprecated  BOOLEAN NOT NULL DEFAULT FALSE,

    -- When an integration is deleted, all of its MCP prompts are also deleted (cascade).
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP resources are file sources that an MCP server is capable of reading.
CREATE TABLE IF NOT EXISTS mcp_resources (
    id             BLOB PRIMARY KEY,
    integration_id BLOB NOT NULL,
    meta           BLOB DEFAULT NULL,
    description    TEXT DEFAULT NULL,
    mime_type      TEXT NOT NULL,
    name           TEXT NOT NULL,
    title          TEXT NOT NULL,
    size           BIGINT NOT NULL,
    uri            TEXT NOT NULL,
    annotations    BLOB DEFAULT NULL,
    created        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified       DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    is_deprecated  BOOLEAN NOT NULL DEFAULT FALSE,

    -- When an integration is deleted, all of its MCP resources are also deleted (cascade).
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE
);

-- MCP tools are tools that an MCP server makes available for a client to call.
CREATE TABLE IF NOT EXISTS mcp_tools (
    id             BLOB PRIMARY KEY,
    integration_id BLOB NOT NULL,
    meta           BLOB DEFAULT NULL,
    description    TEXT DEFAULT NULL,
    name           TEXT NOT NULL,
    title          TEXT NOT NULL,
    input_schema   BLOB DEFAULT NULL,
    output_schema  BLOB DEFAULT NULL,
    annotations    BLOB DEFAULT NULL,
    created        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified       DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    is_deprecated  BOOLEAN NOT NULL DEFAULT FALSE,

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
    experiment_id   BLOB NOT NULL,
    prompt_id       BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (experiment_id, prompt_id),

    -- When an experiment is deleted, all of its MCP prompt associations are also deleted (cascade).
    -- However, if an MCP prompt is associated with an experiment, it cannot be deleted (restrict).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (prompt_id) REFERENCES mcp_prompts(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS experiment_resources (
    experiment_id   BLOB NOT NULL,
    resource_id     BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (experiment_id, resource_id),

    -- When an experiment is deleted, all of its MCP resource associations are also deleted (cascade).
    -- However, if an MCP resource is associated with an experiment, it cannot be deleted (restrict).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (resource_id) REFERENCES mcp_resources(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS experiment_tools (
    experiment_id   BLOB NOT NULL,
    tool_id         BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (experiment_id, tool_id),

    -- When an experiment is deleted, all of its MCP tool associations are also deleted (cascade).
    -- However, if an MCP tool is associated with an experiment, it cannot be deleted (restrict).
    FOREIGN KEY (experiment_id) REFERENCES experiments(id) ON DELETE CASCADE,
    FOREIGN KEY (tool_id) REFERENCES mcp_tools(id) ON DELETE RESTRICT
);

-- Releases snapshot the integrations referenced by their source experiment.
CREATE TABLE IF NOT EXISTS release_integrations (
    release_id      BLOB NOT NULL,
    integration_id  BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (release_id, integration_id),

    -- Removing a release removes its immutable integration snapshot rows.
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    -- Integrations cannot be removed while any release depends on them.
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE RESTRICT
);

-- Releases snapshot the exact MCP capabilities selected by their source experiment.
-- These associations are release-scoped so later experiment edits do not change
-- the capabilities used by an existing deployment.
CREATE TABLE IF NOT EXISTS release_prompts (
    release_id BLOB NOT NULL,
    prompt_id  BLOB NOT NULL,
    created    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (release_id, prompt_id),
    -- Removing a release removes only its immutable association snapshots.
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    -- A prompt cannot be removed while a release still records it.
    FOREIGN KEY (prompt_id) REFERENCES mcp_prompts(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS release_resources (
    release_id  BLOB NOT NULL,
    resource_id BLOB NOT NULL,
    created     DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (release_id, resource_id),
    -- Removing a release removes only its immutable association snapshots.
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    -- A resource cannot be removed while a release still records it.
    FOREIGN KEY (resource_id) REFERENCES mcp_resources(id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS release_tools (
    release_id BLOB NOT NULL,
    tool_id    BLOB NOT NULL,
    created    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (release_id, tool_id),
    -- Removing a release removes only its immutable association snapshots.
    FOREIGN KEY (release_id) REFERENCES releases(id) ON DELETE CASCADE,
    -- A tool cannot be removed while a release still records it.
    FOREIGN KEY (tool_id) REFERENCES mcp_tools(id) ON DELETE RESTRICT
);

-- Generic categories are used to group objects either by user specified relationships,
-- or relationships that are defined outside of Endeavor. Categories are hierarchical
-- and the parent_id column is used to create nested categories.
CREATE TABLE IF NOT EXISTS categories (
    id             BLOB PRIMARY KEY,
    name           TEXT NOT NULL,
    slug           TEXT UNIQUE NOT NULL,
    description    TEXT DEFAULT NULL,
    parent_id      BLOB DEFAULT NULL,
    created        DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    modified       DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

-- Integration categories are used to group integrations into logical categories.
-- These can be user specified categories, specified by the integration itself, or
-- defined by Endeavor.
CREATE TABLE IF NOT EXISTS integration_categories (
    integration_id  BLOB NOT NULL,
    category_id     BLOB NOT NULL,
    created         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    PRIMARY KEY (integration_id, category_id),

    -- When an integration is deleted, all of its category associations are also deleted (cascade).
    -- When a category is deleted, all of its integration associations are also deleted (cascade).
    -- This does not delete either the integration or the category themselves, just the associations.
    FOREIGN KEY (integration_id) REFERENCES integrations(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);
