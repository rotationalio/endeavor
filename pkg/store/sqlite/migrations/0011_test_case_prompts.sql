-- Store the generation used to create this test case.
ALTER TABLE test_cases ADD COLUMN prompt BLOB DEFAULT NULL;
ALTER TABLE test_cases ADD COLUMN generated_by BLOB DEFAULT NULL;