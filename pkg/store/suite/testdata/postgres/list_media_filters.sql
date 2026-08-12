-- ListMedia filter fixtures (requires base_refs.sql).

INSERT INTO media (id, name, description, uri, content_type, file_size, checksum, created_by)
VALUES
    ('00000000-0000-4000-8000-00000000004a', 'list-filter.pdf', 'PDF containing architecture documentation', 's3://fixtures/list-filter.pdf', 'application/pdf', 8, 'list-filter-pdf-checksum', NULL),
    ('00000000-0000-4000-8000-00000000004b', 'list-filter.png', 'Image containing a logo', 's3://fixtures/list-filter.png', 'image/png', 8, 'list-filter-png-checksum', NULL),
    ('00000000-0000-4000-8000-00000000004c', 'list-filter-user.png', 'Image containing a user profile picture', 's3://fixtures/list-filter-user.png', 'image/png', 8, 'list-filter-user-png-checksum', '00000000-0000-4000-8000-000000000015');
