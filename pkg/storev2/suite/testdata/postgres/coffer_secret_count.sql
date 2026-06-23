-- CountCofferSecrets fixtures (requires base_refs.sql).

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    ('00000000-0000-4000-8000-000000000052', 'fixture-count', convert_to('encrypted', 'UTF8'), decode('00000000000040008000000000000026', 'hex'));
