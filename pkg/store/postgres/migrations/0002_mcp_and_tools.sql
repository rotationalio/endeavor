-- Schema for llm tools and MCP servers.
BEGIN;

-- Tools are the primary way to integrate external services into Endeavor. Tools can be
-- used to create MCP servers, webhooks, and other integrations.
CREATE TABLE IF NOT EXISTS llm_tools (
    id              BYTEA PRIMARY KEY,
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(255) UNIQUE NOT NULL,
    description     TEXT DEFAULT '',
    type            VARCHAR(16) NOT NULL,
    status          VARCHAR(16) NOT NULL,
    icon            VARCHAR(255) DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- MCP servers are external tools that may be used to connect Endeavor to external systems.
CREATE TABLE IF NOT EXISTS mcp_servers (
    tool_id         BYTEA NOT NULL,
    server_type     VARCHAR(16) NOT NULL,
    stdio_params    JSONB DEFAULT '{}'::JSONB,
    remote_params   VARCHAR(2000) DEFAULT NULL,
    protocol_version VARCHAR(255) DEFAULT NULL,
    capabilities    JSONB DEFAULT '{}'::JSONB,
    server_info     JSONB DEFAULT '{}'::JSONB,
    instructions    TEXT DEFAULT NULL,
    created         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tool_id)
);

-- Add foreign key constraint to link MCP servers to LLM tools.
ALTER TABLE mcp_servers
    ADD CONSTRAINT fk_mcp_servers_tool FOREIGN KEY (tool_id) REFERENCES llm_tools(id) ON DELETE CASCADE;

COMMIT;