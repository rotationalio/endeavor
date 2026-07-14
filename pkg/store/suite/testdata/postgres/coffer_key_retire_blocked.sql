-- MarkCofferKeyRetired blocked-by-secret fixtures (requires base_refs.sql).

INSERT INTO coffer_keys (key_id, namespace, locker, shibboleth)
VALUES
    (decode('00000000000040008000000000000050', 'hex'), 'fixture-retire-blocked', 'v1', convert_to('fixture-shibboleth', 'UTF8'));

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    ('00000000-0000-4000-8000-000000000051', 'fixture-retire-blocked', convert_to('encrypted', 'UTF8'), decode('00000000000040008000000000000050', 'hex'));
