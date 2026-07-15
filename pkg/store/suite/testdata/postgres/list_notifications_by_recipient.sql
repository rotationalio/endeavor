-- ListNotifications recipient_id filter fixtures (requires base_refs.sql).

INSERT INTO notifications (id, sender_id, recipient_id, type, title, message, is_read, reference_type, reference_id)
VALUES
    ('00000000-0000-4000-8000-00000000004f', '00000000-0000-4000-8000-000000000015', '00000000-0000-4000-8000-000000000016', 'review_request', 'Unread', 'unread message', FALSE, 'experiments', '00000000-0000-4000-8000-00000000001b'),
    ('00000000-0000-4000-8000-000000000050', '00000000-0000-4000-8000-000000000015', '00000000-0000-4000-8000-000000000016', 'review_request', 'Read', 'read message', TRUE, 'experiments', '00000000-0000-4000-8000-00000000001b'),
    ('00000000-0000-4000-8000-000000000051', '00000000-0000-4000-8000-000000000016', '00000000-0000-4000-8000-000000000015', 'review_request', 'Decoy', 'decoy message', FALSE, 'experiments', '00000000-0000-4000-8000-00000000001b');
