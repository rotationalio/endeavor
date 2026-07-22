-- Test case cascade-delete fixtures (requires base_refs.sql).

INSERT INTO test_cases (id, title)
VALUES
    (x'00000000000040008000000000000058', 'Cascade Delete Test Case');

INSERT INTO test_case_versions (id, version, test_case_id, context_type)
VALUES
    (x'00000000000040008000000000000059', 1, x'00000000000040008000000000000058', 'application/json');
