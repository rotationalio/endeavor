-- ListComments filter fixtures (requires base_refs.sql).

INSERT INTO comments (id, object_id, object_type, user_id, content, reply_to)
VALUES
    ('00000000-0000-4000-8000-00000000004d', '00000000-0000-4000-8000-00000000001b', 'experiment', '00000000-0000-4000-8000-000000000015', 'list-filter comment', NULL),
    ('00000000-0000-4000-8000-00000000004e', '00000000-0000-4000-8000-00000000001d', 'generation', '00000000-0000-4000-8000-000000000015', 'decoy comment', NULL);
