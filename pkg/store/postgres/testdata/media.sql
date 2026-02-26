-- User for media tests (media.created_by references users.id).
INSERT INTO users (id, name, email, created, modified) VALUES
    (decode('0199ce7f000100000000000000000001', 'hex'), 'Media Test User', 'media-test@example.com', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Media rows for list/filter tests (varying content_type and created_by).
INSERT INTO media (id, name, description, blobstore_id, content_type, file_size, checksum, created_by, converted_from, created, modified) VALUES
    (decode('0199ce8d000100000000000000000001', 'hex'), 'doc.pdf', NULL, decode('0199ce8d000100000000000000000001', 'hex'), 'application/pdf', 1024, 'sha256-abc', decode('0199ce7f000100000000000000000001', 'hex'), NULL, NOW(), NOW()),
    (decode('0199ce8d000100000000000000000002', 'hex'), 'image.png', 'Screenshot', decode('0199ce8d000100000000000000000002', 'hex'), 'image/png', 2048, 'sha256-def', decode('0199ce7f000100000000000000000001', 'hex'), NULL, NOW(), NOW()),
    (decode('0199ce8d000100000000000000000003', 'hex'), 'other.pdf', NULL, decode('0199ce8d000100000000000000000003', 'hex'), 'application/pdf', 512, 'sha256-ghi', decode('0199ce7f000100000000000000000001', 'hex'), NULL, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;
