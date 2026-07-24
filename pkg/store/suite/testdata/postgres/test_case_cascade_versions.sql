-- Test case cascade-delete fixtures (requires base_refs.sql).

INSERT INTO test_cases (id, title)
VALUES
    ('00000000-0000-4000-8000-000000000058', 'Cascade Delete Test Case');

INSERT INTO test_case_versions (id, version, test_case_id, context_type)
VALUES
    ('00000000-0000-4000-8000-000000000059', 1, '00000000-0000-4000-8000-000000000058', 'application/json');
