-- ListIntegrations status filter fixtures (requires base_refs.sql).

INSERT INTO integrations (id, name, status)
VALUES
    ('00000000-0000-4000-8000-000000000048', 'List Filter Connected Integration', 'connected'),
    ('00000000-0000-4000-8000-000000000049', 'List Filter Pending Integration', 'pending');
