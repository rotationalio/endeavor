-- Release generation cascade fixtures (requires base_refs.sql).

INSERT INTO generations (id, release_id)
VALUES
    (x'0000000000004000800000000000005b', x'00000000000040008000000000000023');
