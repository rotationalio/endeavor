-- CompareAndSwapCofferSecret fixtures (requires base_refs.sql).

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    ('00000000-0000-4000-8000-000000000053', 'fixture-cas', convert_to('cipher-v1', 'UTF8'), decode('00000000000040008000000000000026', 'hex'));
