-- MCPTool schema delete-restricted fixtures (requires base_refs.sql).

INSERT INTO schemas (id, name, slug, mime_type, version)
VALUES
    ('00000000-0000-4000-8000-000000000056', 'MCPTool Delete Restricted Schema', 'mcptool-delete-restricted-schema', 'application/json', '1.0.0');

INSERT INTO mcp_tools (id, integration_id, name, title, input_schema)
VALUES
    ('00000000-0000-4000-8000-000000000057', '00000000-0000-4000-8000-000000000017', 'Delete Restricted Tool', 'Delete Restricted Tool Title', '00000000-0000-4000-8000-000000000056');
