-- CompareAndSwapCofferSecret fixtures (requires base_refs.sql).

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    (x'00000000000040008000000000000053', 'fixture-cas', x'6369706865722D7631', x'00000000000040008000000000000026');
