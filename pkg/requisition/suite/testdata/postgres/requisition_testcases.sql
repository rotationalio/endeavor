-- Requisition testcase fixtures (requires base_refs.sql).

INSERT INTO test_cases (id, title)
VALUES
    ('00000000-0000-4000-8000-000000000060', 'Requisition Task Test Case A'),
    ('00000000-0000-4000-8000-000000000061', 'Requisition Task Test Case B'),
    ('00000000-0000-4000-8000-000000000062', 'Requisition Experiment Test Case'),
    ('00000000-0000-4000-8000-000000000069', '!!!');

INSERT INTO task_test_cases (task_id, test_case_id)
VALUES
    ('00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-000000000060'),
    ('00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-000000000061'),
    ('00000000-0000-4000-8000-000000000013', '00000000-0000-4000-8000-000000000069');

INSERT INTO test_case_versions (id, version, test_case_id, context, context_type)
VALUES
    ('00000000-0000-4000-8000-000000000063', 1, '00000000-0000-4000-8000-000000000060', '{"prompt":"requisition-a","meta":{"tags":["x","y"],"count":2},"enabled":true}', 'application/json'),
    ('00000000-0000-4000-8000-000000000064', 1, '00000000-0000-4000-8000-000000000061', '{"prompt":"requisition-b-v1"}', 'application/json'),
    ('00000000-0000-4000-8000-000000000065', 2, '00000000-0000-4000-8000-000000000061', '{"prompt":"requisition-b-v2"}', 'application/json'),
    ('00000000-0000-4000-8000-000000000066', 1, '00000000-0000-4000-8000-000000000062', '{"prompt":"requisition-experiment"}', 'application/json'),
    ('00000000-0000-4000-8000-00000000006a', 1, '00000000-0000-4000-8000-000000000069', '{"prompt":"requisition-c"}', 'application/json');

INSERT INTO experiment_test_cases (experiment_id, test_case_version_id)
VALUES
    ('00000000-0000-4000-8000-00000000001b', '00000000-0000-4000-8000-000000000066');

INSERT INTO media (id, name, uri, content_type, file_size, checksum)
VALUES
    ('00000000-0000-4000-8000-000000000067', 'requisition-a.txt', 'file://requisition/a.txt', 'text/plain', 16, decode('dfd8da63971a54c9bca75d5bb241849e7737b575d247b168d28c47d62697dca4', 'hex')),
    ('00000000-0000-4000-8000-000000000068', 'requisition-b.txt', 'file://requisition/b.txt', 'text/plain', 16, decode('15de2aca2a3e8eae25cc9656aefad957536ee1d51a0e5122fb597c95d5af64ab', 'hex')),
    ('00000000-0000-4000-8000-00000000006c', 'requisition-a.txt', 'file://requisition/a-dup.txt', 'text/plain', 18, decode('06d88c711cd1cc207883b9d506fb8c82a6eae4e3ca99d928d455072bb93f645c', 'hex'));

INSERT INTO test_case_attachments (test_case_version_id, media_id)
VALUES
    ('00000000-0000-4000-8000-000000000063', '00000000-0000-4000-8000-000000000067'),
    ('00000000-0000-4000-8000-000000000064', '00000000-0000-4000-8000-000000000068'),
    ('00000000-0000-4000-8000-000000000063', '00000000-0000-4000-8000-00000000006c');
