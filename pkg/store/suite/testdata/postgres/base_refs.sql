-- Shared deterministic reference rows for model association tests.

INSERT INTO providers (id, name, slug, endpoint, catalog_url)
VALUES
    ('00000000-0000-4000-8000-000000000011', 'Fixture Provider', 'fixture-provider', 'https://fixture.example/provider', 'https://fixture.example/provider/catalog');

INSERT INTO agents (id, name, slug)
VALUES
    ('00000000-0000-4000-8000-000000000012', 'Fixture Agent', 'fixture-agent');

INSERT INTO tasks (id, agent_id, name, slug, status)
VALUES
    ('00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-000000000012', 'Fixture Task', 'fixture-task', 'draft');

INSERT INTO models (id, name, slug)
VALUES
    ('00000000-0000-4000-8000-000000000014', 'Fixture Model', 'fixture-model');

INSERT INTO users (id, name, email)
VALUES
    ('00000000-0000-4000-8000-000000000015', 'Fixture User A', 'fixture-user-a@example.com'),
    ('00000000-0000-4000-8000-000000000016', 'Fixture User B', 'fixture-user-b@example.com');

INSERT INTO integrations (id, name)
VALUES
    ('00000000-0000-4000-8000-000000000017', 'Fixture Integration');

INSERT INTO categories (id, name, slug)
VALUES
    ('00000000-0000-4000-8000-000000000018', 'Fixture Category', 'fixture-category');

INSERT INTO environments (id, name, slug, provider_id)
VALUES
    ('00000000-0000-4000-8000-00000000001a', 'Fixture Environment', 'fixture-environment', '00000000-0000-4000-8000-000000000011');

INSERT INTO experiments (id, name, slug, task_id, model_id, context_type, input_types, input_modality, output_types, output_modality)
VALUES
    ('00000000-0000-4000-8000-00000000001b', 'Fixture Experiment', 'fixture-experiment', '00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-000000000014', 'application/json', '["application/json"]', 1, '["text/plain"]', 1);

INSERT INTO metrics (id, task_id, name, slug, description, scoring, widget, max_score, min_score, step)
VALUES
    ('00000000-0000-4000-8000-00000000001c', '00000000-0000-4000-8000-000000000013', 'Fixture Metric', 'fixture-metric', 'Fixture metric', 'boolean', 'unknown', 1, 0, 1);

INSERT INTO generations (id, experiment_id)
VALUES
    ('00000000-0000-4000-8000-00000000001d', '00000000-0000-4000-8000-00000000001b');

INSERT INTO test_cases (id, title)
VALUES
    ('00000000-0000-4000-8000-00000000001e', 'Fixture Test Case');

INSERT INTO test_case_versions (id, version, test_case_id, context_type)
VALUES
    ('00000000-0000-4000-8000-00000000001f', 1, '00000000-0000-4000-8000-00000000001e', 'application/json');

INSERT INTO mcp_prompts (id, integration_id, name, title)
VALUES
    ('00000000-0000-4000-8000-000000000020', '00000000-0000-4000-8000-000000000017', 'Fixture Prompt', 'Fixture Prompt Title');

INSERT INTO mcp_resources (id, integration_id, mime_type, name, title, size, uri)
VALUES
    ('00000000-0000-4000-8000-000000000021', '00000000-0000-4000-8000-000000000017', 'text/plain', 'Fixture Resource', 'Fixture Resource Title', 256, 'https://fixture.example/resource');

INSERT INTO mcp_tools (id, integration_id, name, title)
VALUES
    ('00000000-0000-4000-8000-000000000022', '00000000-0000-4000-8000-000000000017', 'Fixture Tool', 'Fixture Tool Title');

INSERT INTO releases (id, task_id, environment_id, version, horizon)
VALUES
    ('00000000-0000-4000-8000-000000000023', '00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-00000000001a', '1.0.0', '{}');

INSERT INTO media (id, name, description, uri, content_type, file_size, checksum)
VALUES
    ('00000000-0000-4000-8000-000000000025', 'fixture-media.bin', 'Media containing business data', 's3://fixtures/fixture-media.bin', 'application/octet-stream', 8, 'fixture-media-checksum');

INSERT INTO coffer_keys (key_id, namespace, locker, shibboleth)
VALUES
    (decode('00000000000040008000000000000026', 'hex'), 'fixture', 'v1', convert_to('fixture-shibboleth', 'UTF8')),
    (decode('00000000000040008000000000000027', 'hex'), 'fixture-rotated', 'v1', convert_to('fixture-shibboleth', 'UTF8'));

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    ('00000000-0000-4000-8000-000000000028', 'fixture', convert_to('encrypted', 'UTF8'), decode('00000000000040008000000000000026', 'hex'));
