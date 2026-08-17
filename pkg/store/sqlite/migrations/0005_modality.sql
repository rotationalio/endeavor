-- Add modality column to the test case versions table
ALTER TABLE test_case_versions ADD COLUMN input_modality SMALLINT NOT NULL DEFAULT 0;