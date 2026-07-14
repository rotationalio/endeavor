-- Generation cascade-delete scores fixtures (requires base_refs.sql).

INSERT INTO generations (id, task_version_id)
VALUES
    ('00000000-0000-4000-8000-00000000005a', '00000000-0000-4000-8000-000000000023');

INSERT INTO scores (reviewer_id, generation_id, metric_id, score)
VALUES
    ('00000000-0000-4000-8000-000000000015', '00000000-0000-4000-8000-00000000005a', '00000000-0000-4000-8000-00000000001c', 0.9);
