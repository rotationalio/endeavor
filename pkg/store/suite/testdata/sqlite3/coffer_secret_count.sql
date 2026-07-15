-- CountCofferSecrets fixtures (requires base_refs.sql).

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    (x'00000000000040008000000000000052', 'fixture-count', x'656e63727970746564', x'00000000000040008000000000000026');
