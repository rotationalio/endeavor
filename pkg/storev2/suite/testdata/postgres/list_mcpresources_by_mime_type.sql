-- ListMCPResources mime_type filter fixtures (requires base_refs.sql).

INSERT INTO mcp_resources (id, integration_id, mime_type, name, title, size, uri)
VALUES
    ('00000000-0000-4000-8000-000000000046', '00000000-0000-4000-8000-000000000017', 'text/plain', 'List Filter Plain Resource', 'List Filter Plain Resource Title', 128, 'https://fixture.example/list-filter-plain'),
    ('00000000-0000-4000-8000-000000000047', '00000000-0000-4000-8000-000000000017', 'application/json', 'List Filter JSON Resource', 'List Filter JSON Resource Title', 256, 'https://fixture.example/list-filter-json');
