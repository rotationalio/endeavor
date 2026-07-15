-- Generation cascade-delete scores fixtures (requires base_refs.sql).

INSERT INTO generations (id, task_version_id)
VALUES
    (x'0000000000004000800000000000005a', x'00000000000040008000000000000023');

INSERT INTO scores (reviewer_id, generation_id, metric_id, score)
VALUES
    (x'00000000000040008000000000000015', x'0000000000004000800000000000005a', x'0000000000004000800000000000001c', 0.9);
