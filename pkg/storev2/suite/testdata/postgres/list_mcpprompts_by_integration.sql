-- ListMCPPrompts integration_id filter fixtures (requires base_refs.sql).

INSERT INTO integrations (id, name)
VALUES
    ('00000000-0000-4000-8000-000000000044', 'List Filter Other Integration');

INSERT INTO mcp_prompts (id, integration_id, name, title)
VALUES
    ('00000000-0000-4000-8000-000000000043', '00000000-0000-4000-8000-000000000017', 'List Filter Prompt', 'List Filter Prompt Title'),
    ('00000000-0000-4000-8000-000000000045', '00000000-0000-4000-8000-000000000044', 'List Filter Other Prompt', 'List Filter Other Prompt Title');
