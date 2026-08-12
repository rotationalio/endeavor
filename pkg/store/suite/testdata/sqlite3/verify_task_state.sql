-- VerifyAndUpdateTaskState test fixtures (requires base_refs.sql).

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    (x'00000000000040008000000000000028', x'00000000000040008000000000000012', 'Verify Empty Task', 'verify-empty-task', 'draft');

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    (x'00000000000040008000000000000029', x'00000000000040008000000000000012', 'Verify Complete Draft Task', 'verify-complete-draft-task', 'draft'),
    (x'0000000000004000800000000000002a', x'00000000000040008000000000000012', 'Verify Experimenting Task', 'verify-experimenting-task', 'experimenting'),
    (x'0000000000004000800000000000002b', x'00000000000040008000000000000012', 'Verify Deployed Task', 'verify-deployed-task', 'deployed');

INSERT INTO experiments (id, name, slug, task_id, model_id, context_type, input_types, input_modality, output_types, output_modality)
VALUES
    (x'0000000000004000800000000000002c', 'Verify Complete Draft Experiment', 'verify-complete-draft-experiment', x'00000000000040008000000000000029', x'00000000000040008000000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1),
    (x'0000000000004000800000000000002d', 'Verify Experimenting Experiment', 'verify-experimenting-experiment', x'0000000000004000800000000000002a', x'00000000000040008000000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1),
    (x'0000000000004000800000000000002e', 'Verify Deployed Experiment', 'verify-deployed-experiment', x'0000000000004000800000000000002b', x'00000000000040008000000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1);

INSERT INTO metrics (id, task_id, name, slug, description, scoring, widget, max_score, min_score, step)
VALUES
    (x'0000000000004000800000000000002f', x'00000000000040008000000000000029', 'Verify Complete Draft Metric', 'verify-complete-draft-metric', 'Verify metric', 'boolean', 'unknown', 1, 0, 1),
    -- no metric for experimenting task that is meant to be demoted to draft
    (x'00000000000040008000000000000031', x'0000000000004000800000000000002b', 'Verify Deployed Metric', 'verify-deployed-metric', 'Verify metric', 'boolean', 'unknown', 1, 0, 1);

INSERT INTO test_cases (id, title)
VALUES
    (x'00000000000040008000000000000032', 'Verify Complete Draft Test Case'),
    (x'00000000000040008000000000000033', 'Verify Experimenting Test Case'),
    (x'00000000000040008000000000000034', 'Verify Deployed Test Case');

INSERT INTO task_test_cases (task_id, test_case_id)
VALUES
    (x'00000000000040008000000000000029', x'00000000000040008000000000000032'),
    (x'0000000000004000800000000000002a', x'00000000000040008000000000000033'),
    (x'0000000000004000800000000000002b', x'00000000000040008000000000000034');

INSERT INTO releases (id, task_id, experiment_id, environment_id, version, horizon, deployed_on)
VALUES
    (x'00000000000040008000000000000037', x'0000000000004000800000000000002b', x'0000000000004000800000000000002e', x'0000000000004000800000000000001a', '1.0.0', '{}', '2026-01-01T00:00:00Z');
