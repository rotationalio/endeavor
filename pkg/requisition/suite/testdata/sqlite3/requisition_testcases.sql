-- Requisition testcase fixtures (requires base_refs.sql).

INSERT INTO test_cases (id, title)
VALUES
    (x'00000000000040008000000000000060', 'Requisition Task Test Case A'),
    (x'00000000000040008000000000000061', 'Requisition Task Test Case B'),
    (x'00000000000040008000000000000062', 'Requisition Experiment Test Case'),
    (x'00000000000040008000000000000069', '!!!');

INSERT INTO task_test_cases (task_id, test_case_id)
VALUES
    (x'00000000000040008000000000000013', x'00000000000040008000000000000060'),
    (x'00000000000040008000000000000013', x'00000000000040008000000000000061'),
    (x'00000000000040008000000000000013', x'00000000000040008000000000000069');

INSERT INTO test_case_versions (id, version, test_case_id, context, context_type)
VALUES
    (x'00000000000040008000000000000063', 1, x'00000000000040008000000000000060', '{"prompt":"requisition-a","meta":{"tags":["x","y"],"count":2},"enabled":true}', 'application/json'),
    (x'00000000000040008000000000000064', 1, x'00000000000040008000000000000061', '{"prompt":"requisition-b-v1"}', 'application/json'),
    (x'00000000000040008000000000000065', 2, x'00000000000040008000000000000061', '{"prompt":"requisition-b-v2"}', 'application/json'),
    (x'00000000000040008000000000000066', 1, x'00000000000040008000000000000062', '{"prompt":"requisition-experiment"}', 'application/json'),
    (x'0000000000004000800000000000006a', 1, x'00000000000040008000000000000069', '{"prompt":"requisition-c"}', 'application/json');

INSERT INTO experiment_test_cases (experiment_id, test_case_version_id)
VALUES
    (x'0000000000004000800000000000001b', x'00000000000040008000000000000066');

INSERT INTO media (id, name, uri, content_type, file_size, checksum)
VALUES
    (x'00000000000040008000000000000067', 'requisition-a.txt', 'file://requisition/a.txt', 'text/plain', 16, x'dfd8da63971a54c9bca75d5bb241849e7737b575d247b168d28c47d62697dca4'),
    (x'00000000000040008000000000000068', 'requisition-b.txt', 'file://requisition/b.txt', 'text/plain', 16, x'15de2aca2a3e8eae25cc9656aefad957536ee1d51a0e5122fb597c95d5af64ab'),
    (x'0000000000004000800000000000006c', 'requisition-a.txt', 'file://requisition/a-dup.txt', 'text/plain', 18, x'06d88c711cd1cc207883b9d506fb8c82a6eae4e3ca99d928d455072bb93f645c');

INSERT INTO test_case_attachments (test_case_version_id, media_id)
VALUES
    (x'00000000000040008000000000000063', x'00000000000040008000000000000067'),
    (x'00000000000040008000000000000064', x'00000000000040008000000000000068'),
    (x'00000000000040008000000000000063', x'0000000000004000800000000000006c');
