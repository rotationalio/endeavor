// Package vault adapts Endeavor's database ([go.rtnl.ai/endeavor/pkg/store.VaultSecretStore]) to
// [go.rtnl.ai/x/vault.Storage]. Cryptography and the developer-facing API live in
// [go.rtnl.ai/x/vault.Vault]: encryption, minting ids, and plaintext helpers. This package
// is the persistence bridge used when the server wires up the process-wide vault.
//
// # SecretStorage and Identifier
//
// [SecretStorage] implements [go.rtnl.ai/x/vault.Storage].
//
// [ULIDIdentifier] implements [go.rtnl.ai/x/vault.Identifier].
//
// # Configuration
//
// Configure the vault with [go.rtnl.ai/endeavor/pkg/config.VaultConfig]. Set ENDEAVOR_VAULT_AES_KEY_HEX to a
// 64-character hex string (32 bytes of key material for AES-256-GCM). The value is
// loaded with the rest of application config and validated (non-empty, valid hex,
// decodes to exactly 32 bytes).
//
// # Server startup
//
// The Endeavor HTTP server initializes x/vault once during [go.rtnl.ai/endeavor/pkg/server.New]: it opens the
// store, decodes the configured key, then calls [go.rtnl.ai/x/vault.Init] with [NewSecretStorage],
// which registers backing storage for the singleton [go.rtnl.ai/x/vault.Vault]. Application and handler
// code should use [go.rtnl.ai/x/vault.SnapshotVault] after startup—not construct storage or call
// Init again in normal operation.
//
// # Using x/vault after Init (plaintext API)
//
// [go.rtnl.ai/x/vault.SnapshotVault] returns [*go.rtnl.ai/x/vault.Vault]. Call [go.rtnl.ai/x/vault.Vault.Store]
// (mints an id via [ULIDIdentifier]), [go.rtnl.ai/x/vault.Vault.Retrieve], [go.rtnl.ai/x/vault.Vault.Update],
// [go.rtnl.ai/x/vault.Vault.AtomicUpdate], and [go.rtnl.ai/x/vault.Vault.Delete]; ciphertext is persisted through
// [SecretStorage].
//
//	import (
//		"context"
//		"errors"
//
//		xvault "go.rtnl.ai/x/vault"
//	)
//
//	func example(ctx context.Context) error {
//		v, ok := xvault.SnapshotVault()
//		if !ok {
//			return errors.New("vault not initialized")
//		}
//		const ns = "integrations/oauth"
//
//		// Store encrypts and inserts a new row; id is a minted ULID string.
//		id, err := v.Store(ctx, ns, []byte(`{"refresh":"..."}`))
//		if err != nil {
//			return err
//		}
//
//		// Retrieve reads ciphertext and decrypts; plain equals the bytes originally passed to Store.
//		plain, err := v.Retrieve(ctx, ns, id)
//		if err != nil {
//			return err
//		}
//
//		// Update replaces ciphertext for id without checking prior plaintext (last writer wins).
//		if err := v.Update(ctx, ns, id, []byte(`{"refresh":"rotated"}`)); err != nil {
//			return err
//		}
//
//		// AtomicUpdate swaps only if stored plaintext still matches currentPlain (CAS across decrypt + row).
//		if err := v.AtomicUpdate(ctx, ns, id, []byte(`{"refresh":"rotated"}`), []byte(`{"refresh":"newer"}`)); err != nil {
//			return err
//		}
//
//		// Delete removes the row; missing rows are treated as success (idempotent).
//		return v.Delete(ctx, ns, id)
//	}
package vault

import (
	"context"
	"errors"

	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	xvault "go.rtnl.ai/x/vault"
)

// SecretStorage adapts [go.rtnl.ai/endeavor/pkg/store.VaultSecretStore] to [go.rtnl.ai/x/vault.Storage].
type SecretStorage struct {
	Store store.VaultSecretStore
}

// NewSecretStorage wraps the store implementation.
func NewSecretStorage(s store.VaultSecretStore) *SecretStorage {
	return &SecretStorage{Store: s}
}

// Create implements [go.rtnl.ai/x/vault.Storage].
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

// Get implements [go.rtnl.ai/x/vault.Storage].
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

// Replace implements [go.rtnl.ai/x/vault.Storage].
func (a *SecretStorage) Replace(ctx context.Context, namespace, id string, ciphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.ReplaceVaultSecret(ctx, namespace, uid, ciphertext))
}

// Delete implements [go.rtnl.ai/x/vault.Storage].
func (a *SecretStorage) Delete(ctx context.Context, namespace, id string) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.DeleteVaultSecret(ctx, namespace, uid))
}

// CompareAndSwap implements [go.rtnl.ai/x/vault.Storage].
func (a *SecretStorage) CompareAndSwap(ctx context.Context, namespace, id string, oldCiphertext, newCiphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.CompareAndSwapVaultSecret(ctx, namespace, uid, oldCiphertext, newCiphertext))
}

// mapErr translates Endeavor store errors into x/vault sentinel errors where applicable.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, endeavorerrs.ErrNotFound) {
		return xvault.ErrNotFound
	}
	if errors.Is(err, endeavorerrs.ErrCASFailed) {
		return xvault.ErrCASFailed
	}
	if errors.Is(err, endeavorerrs.ErrAlreadyExists) {
		return xvault.ErrDuplicateKey
	}
	return err
}
