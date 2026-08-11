-- ListMedia filter fixtures (requires base_refs.sql).

INSERT INTO media (id, name, description, uri, content_type, file_size, checksum, created_by)
VALUES
    (x'0000000000004000800000000000004a', 'list-filter.pdf', 'PDF containing architecture documentation', 's3://fixtures/list-filter.pdf', 'application/pdf', 8, 'list-filter-pdf-checksum', NULL),
    (x'0000000000004000800000000000004b', 'list-filter.png', 'Image containing a logo', 's3://fixtures/list-filter.png', 'image/png', 8, 'list-filter-png-checksum', NULL),
    (x'0000000000004000800000000000004c', 'list-filter-user.png', 'Image containing a user profile picture', 's3://fixtures/list-filter-user.png', 'image/png', 8, 'list-filter-user-png-checksum', x'00000000000040008000000000000015');
