-- Only histories starting at zero used the old numbering convention.
CREATE TEMP TABLE zero_based_test_cases AS
SELECT test_case_id
FROM test_case_versions
GROUP BY test_case_id
HAVING MIN(version) = 0;

-- Stage the new numbers as negatives to avoid collisions with existing
-- (test_case_id, version) pairs while shifting each history up by one.
UPDATE test_case_versions
SET version = -version - 1
WHERE test_case_id IN (SELECT test_case_id FROM zero_based_test_cases);

UPDATE test_case_versions
SET version = -version
WHERE test_case_id IN (SELECT test_case_id FROM zero_based_test_cases);

DROP TABLE zero_based_test_cases;
