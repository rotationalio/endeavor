-- ListMCPPrompts integration_id filter fixtures (requires base_refs.sql).

INSERT INTO integrations (id, name)
VALUES
    (x'00000000000040008000000000000044', 'List Filter Other Integration');

INSERT INTO mcp_prompts (id, integration_id, name, title)
VALUES
    (x'00000000000040008000000000000043', x'00000000000040008000000000000017', 'List Filter Prompt', 'List Filter Prompt Title'),
    (x'00000000000040008000000000000045', x'00000000000040008000000000000044', 'List Filter Other Prompt', 'List Filter Other Prompt Title');
