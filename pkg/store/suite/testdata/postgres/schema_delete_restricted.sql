-- Schema delete-restricted fixtures (requires base_refs.sql).

INSERT INTO schemas (id, name, slug, mime_type, version)
VALUES
    ('00000000-0000-4000-8000-000000000054', 'Delete Restricted Schema', 'delete-restricted-schema', 'application/json', '1.0.0');

INSERT INTO experiments (id, name, slug, task_id, model_id, context_type, input_types, input_modality, input_schema_id, output_types, output_modality)
VALUES
    ('00000000-0000-4000-8000-000000000055', 'Delete Restricted Experiment', 'delete-restricted-experiment', '00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-000000000014', 'application/json', '["application/json"]', 1, '00000000-0000-4000-8000-000000000054', '["text/plain"]', 1);
