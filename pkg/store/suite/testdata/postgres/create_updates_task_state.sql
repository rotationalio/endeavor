-- Create-hook task state fixtures (requires base_refs.sql).
-- Task A: draft with task_test_cases + experiment, no metric.
-- Task B: draft with task_test_cases + metric, no experiment.

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    ('00000000-0000-4000-8000-000000000019', '00000000-0000-4000-8000-000000000012', 'Fixture Task Metric Create Hook', 'fixture-task-metric-create-hook', 'draft'),
    ('00000000-0000-4000-8000-000000000024', '00000000-0000-4000-8000-000000000012', 'Fixture Task Experiment Create Hook', 'fixture-task-experiment-create-hook', 'draft');

INSERT INTO test_cases (id, title)
VALUES
    ('00000000-0000-4000-8000-000000000038', 'Fixture Test Case Metric Create Hook'),
    ('00000000-0000-4000-8000-000000000039', 'Fixture Test Case Experiment Create Hook');

INSERT INTO task_test_cases (task_id, test_case_id)
VALUES
    ('00000000-0000-4000-8000-000000000019', '00000000-0000-4000-8000-000000000038'),
    ('00000000-0000-4000-8000-000000000024', '00000000-0000-4000-8000-000000000039');

INSERT INTO experiments (id, name, slug, task_id, model_id, context_type, input_types, input_modality, output_types, output_modality)
VALUES
    ('00000000-0000-4000-8000-000000000035', 'Fixture Experiment Metric Create Hook', 'fixture-experiment-metric-create-hook', '00000000-0000-4000-8000-000000000019', '00000000-0000-4000-8000-000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1);

INSERT INTO metrics (id, task_id, name, slug, description, scoring, widget, max_score, min_score, step)
VALUES
    ('00000000-0000-4000-8000-000000000036', '00000000-0000-4000-8000-000000000024', 'Fixture Metric Experiment Create Hook', 'fixture-metric-experiment-create-hook', 'Fixture metric', 'boolean', 'unknown', 1, 0, 1);
