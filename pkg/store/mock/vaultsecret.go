package mock

// Callback-based test doubles for VaultSecret store and transaction hooks.

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// VaultSecret Txn methods
//=============================================================================

// CreateVaultSecret delegates to [Tx.OnCreateVaultSecret].
func (t *Tx) CreateVaultSecret(row *models.VaultSecret) error {
	t.incCall("CreateVaultSecret")
	mustOn("OnCreateVaultSecret", t.OnCreateVaultSecret)
	return t.OnCreateVaultSecret(row)
}

// ReplaceVaultSecret delegates to [Tx.OnReplaceVaultSecret].
func (t *Tx) ReplaceVaultSecret(namespace string, id ulid.ULID, ciphertext []byte) error {
	t.incCall("ReplaceVaultSecret")
	mustOn("OnReplaceVaultSecret", t.OnReplaceVaultSecret)
	return t.OnReplaceVaultSecret(namespace, id, ciphertext)
}

// RetrieveVaultSecret delegates to [Tx.OnRetrieveVaultSecret].
func (t *Tx) RetrieveVaultSecret(namespace string, id ulid.ULID) (*models.VaultSecret, error) {
	t.incCall("RetrieveVaultSecret")
	mustOn("OnRetrieveVaultSecret", t.OnRetrieveVaultSecret)
	return t.OnRetrieveVaultSecret(namespace, id)
}

// DeleteVaultSecret delegates to [Tx.OnDeleteVaultSecret].
func (t *Tx) DeleteVaultSecret(namespace string, id ulid.ULID) error {
	t.incCall("DeleteVaultSecret")
	mustOn("OnDeleteVaultSecret", t.OnDeleteVaultSecret)
	return t.OnDeleteVaultSecret(namespace, id)
}

// CompareAndSwapVaultSecret delegates to [Tx.OnCompareAndSwapVaultSecret].
func (t *Tx) CompareAndSwapVaultSecret(namespace string, id ulid.ULID, oldCipher, newCipher []byte) error {
	t.incCall("CompareAndSwapVaultSecret")
	mustOn("OnCompareAndSwapVaultSecret", t.OnCompareAndSwapVaultSecret)
	return t.OnCompareAndSwapVaultSecret(namespace, id, oldCipher, newCipher)
}

//=============================================================================
// VaultSecret Store methods
//=============================================================================

// CreateVaultSecret delegates to [Store.OnCreateVaultSecret].
func (s *Store) CreateVaultSecret(ctx context.Context, row *models.VaultSecret) error {
	s.incCall("CreateVaultSecret")
	fn, _ := s.takeOn("OnCreateVaultSecret").(func(context.Context, *models.VaultSecret) error)
	mustOn("OnCreateVaultSecret", fn)
	return fn(ctx, row)
}

// ReplaceVaultSecret delegates to [Store.OnReplaceVaultSecret].
func (s *Store) ReplaceVaultSecret(ctx context.Context, namespace string, id ulid.ULID, ciphertext []byte) error {
	s.incCall("ReplaceVaultSecret")
	fn, _ := s.takeOn("OnReplaceVaultSecret").(func(context.Context, string, ulid.ULID, []byte) error)
	mustOn("OnReplaceVaultSecret", fn)
	return fn(ctx, namespace, id, ciphertext)
}

// RetrieveVaultSecret delegates to [Store.OnRetrieveVaultSecret].
func (s *Store) RetrieveVaultSecret(ctx context.Context, namespace string, id ulid.ULID) (*models.VaultSecret, error) {
	s.incCall("RetrieveVaultSecret")
	fn, _ := s.takeOn("OnRetrieveVaultSecret").(func(context.Context, string, ulid.ULID) (*models.VaultSecret, error))
	mustOn("OnRetrieveVaultSecret", fn)
	return fn(ctx, namespace, id)
}

// DeleteVaultSecret delegates to [Store.OnDeleteVaultSecret].
func (s *Store) DeleteVaultSecret(ctx context.Context, namespace string, id ulid.ULID) error {
	s.incCall("DeleteVaultSecret")
	fn, _ := s.takeOn("OnDeleteVaultSecret").(func(context.Context, string, ulid.ULID) error)
	mustOn("OnDeleteVaultSecret", fn)
	return fn(ctx, namespace, id)
}

// CompareAndSwapVaultSecret delegates to [Store.OnCompareAndSwapVaultSecret].
func (s *Store) CompareAndSwapVaultSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher []byte) error {
	s.incCall("CompareAndSwapVaultSecret")
	fn, _ := s.takeOn("OnCompareAndSwapVaultSecret").(func(context.Context, string, ulid.ULID, []byte, []byte) error)
	mustOn("OnCompareAndSwapVaultSecret", fn)
	return fn(ctx, namespace, id, oldCipher, newCipher)
}
