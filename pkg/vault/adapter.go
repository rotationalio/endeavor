// Package vault bridges Endeavor's [store.VaultSecretStore] with [go.rtnl.ai/x/vault].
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

// SecretStorage adapts [store.VaultSecretStore] to [xvault.Storage].
type SecretStorage struct {
	Store store.VaultSecretStore
}

// NewSecretStorage wraps the store implementation.
func NewSecretStorage(s store.VaultSecretStore) *SecretStorage {
	return &SecretStorage{Store: s}
}

// Create implements [xvault.Storage].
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

// Get implements [xvault.Storage].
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

// Replace implements [xvault.Storage].
func (a *SecretStorage) Replace(ctx context.Context, namespace, id string, ciphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.ReplaceVaultSecret(ctx, namespace, uid, ciphertext))
}

// Delete implements [xvault.Storage].
func (a *SecretStorage) Delete(ctx context.Context, namespace, id string) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.DeleteVaultSecret(ctx, namespace, uid))
}

// CompareAndSwap implements [xvault.Storage].
func (a *SecretStorage) CompareAndSwap(ctx context.Context, namespace, id string, oldCiphertext, newCiphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(a.Store.CompareAndSwapVaultSecret(ctx, namespace, uid, oldCiphertext, newCiphertext))
}

// mapErr translates Endeavor store errors into go.rtnl.ai/x/vault sentinel errors where applicable.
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
