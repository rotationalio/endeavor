-- Store the prompt used to generate this test case.
ALTER TABLE test_cases ADD COLUMN prompt JSONB DEFAULT NULL;
ALTER TABLE test_cases ADD COLUMN generated_by JSONB DEFAULT NULL;