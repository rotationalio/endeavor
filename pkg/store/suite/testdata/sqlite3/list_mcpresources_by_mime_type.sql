-- ListMCPResources mime_type filter fixtures (requires base_refs.sql).

INSERT INTO mcp_resources (id, integration_id, mime_type, name, title, size, uri)
VALUES
    (x'00000000000040008000000000000046', x'00000000000040008000000000000017', 'text/plain', 'List Filter Plain Resource', 'List Filter Plain Resource Title', 128, 'https://fixture.example/list-filter-plain'),
    (x'00000000000040008000000000000047', x'00000000000040008000000000000017', 'application/json', 'List Filter JSON Resource', 'List Filter JSON Resource Title', 256, 'https://fixture.example/list-filter-json');
