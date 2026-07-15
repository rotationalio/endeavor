-- ListIntegrations status filter fixtures (requires base_refs.sql).

INSERT INTO integrations (id, name, status)
VALUES
    (x'00000000000040008000000000000048', 'List Filter Connected Integration', 'connected'),
    (x'00000000000040008000000000000049', 'List Filter Pending Integration', 'pending');
