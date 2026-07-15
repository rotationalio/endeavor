-- MarkCofferKeyRetired blocked-by-secret fixtures (requires base_refs.sql).

INSERT INTO coffer_keys (key_id, namespace, locker, shibboleth)
VALUES
    (x'00000000000040008000000000000050', 'fixture-retire-blocked', 'v1', x'666978747572652D73686962');

INSERT INTO coffer_secrets (id, namespace, ciphertext, key_id)
VALUES
    (x'00000000000040008000000000000051', 'fixture-retire-blocked', x'656e63727970746564', x'00000000000040008000000000000050');
