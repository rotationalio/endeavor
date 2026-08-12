-- VerifyAndUpdateTaskState test fixtures (requires base_refs.sql).

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    ('00000000-0000-4000-8000-000000000028', '00000000-0000-4000-8000-000000000012', 'Verify Empty Task', 'verify-empty-task', 'draft');

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    ('00000000-0000-4000-8000-000000000029', '00000000-0000-4000-8000-000000000012', 'Verify Complete Draft Task', 'verify-complete-draft-task', 'draft'),
    ('00000000-0000-4000-8000-00000000002a', '00000000-0000-4000-8000-000000000012', 'Verify Experimenting Task', 'verify-experimenting-task', 'experimenting'),
    ('00000000-0000-4000-8000-00000000002b', '00000000-0000-4000-8000-000000000012', 'Verify Deployed Task', 'verify-deployed-task', 'deployed');

INSERT INTO experiments (id, name, slug, task_id, model_id, context_type, input_types, input_modality, output_types, output_modality)
VALUES
    ('00000000-0000-4000-8000-00000000002c', 'Verify Complete Draft Experiment', 'verify-complete-draft-experiment', '00000000-0000-4000-8000-000000000029', '00000000-0000-4000-8000-000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1),
    ('00000000-0000-4000-8000-00000000002d', 'Verify Experimenting Experiment', 'verify-experimenting-experiment', '00000000-0000-4000-8000-00000000002a', '00000000-0000-4000-8000-000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1),
    ('00000000-0000-4000-8000-00000000002e', 'Verify Deployed Experiment', 'verify-deployed-experiment', '00000000-0000-4000-8000-00000000002b', '00000000-0000-4000-8000-000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1);

INSERT INTO metrics (id, task_id, name, slug, description, scoring, widget, max_score, min_score, step)
VALUES
    ('00000000-0000-4000-8000-00000000002f', '00000000-0000-4000-8000-000000000029', 'Verify Complete Draft Metric', 'verify-complete-draft-metric', 'Verify metric', 'boolean', 'unknown', 1, 0, 1),
    -- no metric for experimenting task that is meant to be demoted to draft
    ('00000000-0000-4000-8000-000000000031', '00000000-0000-4000-8000-00000000002b', 'Verify Deployed Metric', 'verify-deployed-metric', 'Verify metric', 'boolean', 'unknown', 1, 0, 1);

INSERT INTO test_cases (id, title)
VALUES
    ('00000000-0000-4000-8000-000000000032', 'Verify Complete Draft Test Case'),
    ('00000000-0000-4000-8000-000000000033', 'Verify Experimenting Test Case'),
    ('00000000-0000-4000-8000-000000000034', 'Verify Deployed Test Case');

INSERT INTO task_test_cases (task_id, test_case_id)
VALUES
    ('00000000-0000-4000-8000-000000000029', '00000000-0000-4000-8000-000000000032'),
    ('00000000-0000-4000-8000-00000000002a', '00000000-0000-4000-8000-000000000033'),
    ('00000000-0000-4000-8000-00000000002b', '00000000-0000-4000-8000-000000000034');

INSERT INTO releases (id, task_id, experiment_id, environment_id, version, horizon, deployed_on)
VALUES
    ('00000000-0000-4000-8000-000000000037', '00000000-0000-4000-8000-00000000002b', '00000000-0000-4000-8000-00000000002e', '00000000-0000-4000-8000-00000000001a', '1.0.0', '{}', '2026-01-01T00:00:00Z');
