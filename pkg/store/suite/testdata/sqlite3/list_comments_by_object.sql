-- ListComments filter fixtures (requires base_refs.sql).

INSERT INTO comments (id, object_id, object_type, user_id, content, reply_to)
VALUES
    (x'0000000000004000800000000000004d', x'0000000000004000800000000000001b', 'experiment', x'00000000000040008000000000000015', 'list-filter comment', NULL),
    (x'0000000000004000800000000000004e', x'0000000000004000800000000000001d', 'generation', x'00000000000040008000000000000015', 'decoy comment', NULL);
