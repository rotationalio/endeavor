// Package vault connects Endeavor's `vault_secrets` table to [vault/v1]—your
// code works with plaintext secrets, while Postgres stores opaque ciphertext
// (per-row envelope from that library: X25519, HKDF, AES-GCM, and its wire
// metadata). Use it for app-owned secrets at rest, not for TLS material,
// cookies, or auth tokens from other systems.
//
// [SecretStorage] is the [vault/storage.Storage] adapter over [store.VaultSecretStore];
// you typically obtain the store where [server] already opens it. Rows are keyed
// by namespace and a ULID string; [ULIDIdentifier] satisfies [vault/identifier.Identifier]
// for minting and validating ids.
//
// [Init], [Default], and [MustDefault] in global.go hold the process-wide [vault.Vault].
// Argon2id derives a wrapping key, [vault/v1.New] builds the vault, and a mutex
// guards the pointer. After startup, use [Default] when "no vault yet" is fine,
// and [MustDefault] only where forgetting to call [Init] should panic. This package
// is a small bridge, not a secrets product (no UI, rotation service, or HSM story here).
//
// # Configuration
//
// Load [config.VaultConfig] from the environment: ENDEAVOR_VAULT_PASSWORD
// (required; never log or echo it) and ENDEAVOR_VAULT_SALT (required; 32 hex chars,
// 16 bytes of salt). [server] opens the store, then [Init] receives that store and
// config. Derivation uses [vault/keys.MemoryConstrainedParams] (RFC 9106 second
// profile, 64 MiB) so memory stays bounded; switching to [vault/keys.DefaultParams]
// is a deliberate ops choice (~2 GiB per derive). Right after [Init] succeeds, call
// [config.WipeVaultPassword] on any other [config.Config] values that still hold the
// password (e.g., the server's own copy) to shorten how long the secret sits in RAM.
//
// # Using the vault
//
// At call sites, take a [vault.Vault] from [Default] or [MustDefault]. The usual
// operations store new values, read and update plaintext, compare-and-swap on
// expected ciphertext, delete idempotently, and move data between namespaces.
// Choose namespace strings by feature or domain so v1 metadata stays meaningful
// (e.g. separate namespaces for integration payloads vs. other kinds).
//
// Returned errors use [vault/errors] sentinels such as [vault/errors.ErrNotFound],
// [vault/errors.ErrWrongCurrent], [vault/errors.ErrDuplicateKey], [vault/errors.ErrCASFailed],
// and [vault/errors.ErrStorage], often wrapped with [errors.Join]. [mapErr] maps [errors]
// store codes to those values for the SQL layer; decoding or crypto issues surface
// as [vault/v1/errors] types instead.
//
// Ciphertext on disk follows the v1 wire format only. Keep ENDEAVOR_VAULT_SALT
// stable for a given deployment so the same password always yields the same key;
// salt is not a per-row secret, it is deployment state like any other infra constant.
//
// Tests in this directory use [vault/vaulttest]: [vault/vaulttest.StorageConforms] against
// [SecretStorage] on real Postgres, and [vault/vaulttest.IdentifierConforms] for [ULIDIdentifier].
package vault

import (
	"context"
	"errors"

	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	verrors "go.rtnl.ai/x/vault/errors"
)

// SecretStorage adapts [store.VaultSecretStore] to [rtnl.ai/x/vault/storage.Storage].
type SecretStorage struct {
	Store store.VaultSecretStore
}

// NewSecretStorage wraps the store implementation.
func NewSecretStorage(s store.VaultSecretStore) *SecretStorage {
	return &SecretStorage{Store: s}
}

// Create implements [rtnl.ai/x/vault/storage.Storage].
func (a *SecretStorage) Create(ctx context.Context, namespace, id string, ciphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	row := &models.VaultSecret{
		Namespace:  namespace,
		ID:         uid,
		Ciphertext: ciphertext,
	}
	return mapErr(a.Store.CreateVaultSecret(ctx, row))
}

// Get implements [rtnl.ai/x/vault/storage.Storage].
func (a *SecretStorage) Get(ctx context.Context, namespace, id string) ([]byte, error) {
	uid, err := ulid.Parse(id)
	if err != nil {
		return nil, err
	}
	row, err := a.Store.RetrieveVaultSecret(ctx, namespace, uid)
	if err != nil {
		return nil, mapErr(err)
	}
	return row.Ciphertext, nil
}

// Replace implements [rtnl.ai/x/vault/storage.Storage].
func (a *SecretStorage) Replace(ctx context.Context, namespace, id string, ciphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.ReplaceVaultSecret(ctx, namespace, uid, ciphertext))
}

// Delete implements [rtnl.ai/x/vault/storage.Storage].
func (a *SecretStorage) Delete(ctx context.Context, namespace, id string) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.DeleteVaultSecret(ctx, namespace, uid))
}

// CompareAndSwap implements [rtnl.ai/x/vault/storage.Storage].
func (a *SecretStorage) CompareAndSwap(ctx context.Context, namespace, id string, oldCiphertext, newCiphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.CompareAndSwapVaultSecret(ctx, namespace, uid, oldCiphertext, newCiphertext))
}

// mapErr translates [pkg/errors] values into [rtnl.ai/x/vault/errors] sentinels where applicable.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, endeavorerrs.ErrNotFound) {
		return verrors.ErrNotFound
	}
	if errors.Is(err, endeavorerrs.ErrCASFailed) {
		return verrors.ErrCASFailed
	}
	if errors.Is(err, endeavorerrs.ErrAlreadyExists) {
		return verrors.ErrDuplicateKey
	}
	return err
}
