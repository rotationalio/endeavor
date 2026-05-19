package mock

// Callback-based test doubles for CofferSecret store and transaction hooks.

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// CofferSecret Txn methods
//=============================================================================

// CreateSecret delegates to [Tx.OnCreateSecret].
func (t *Tx) CreateSecret(row *models.CofferSecret) error {
	t.incCall("CreateSecret")
	mustOn("OnCreateSecret", t.OnCreateSecret)
	return t.OnCreateSecret(row)
}

// ReplaceSecret delegates to [Tx.OnReplaceSecret].
func (t *Tx) ReplaceSecret(namespace string, id ulid.ULID, ciphertext, keyID []byte) error {
	t.incCall("ReplaceSecret")
	mustOn("OnReplaceSecret", t.OnReplaceSecret)
	return t.OnReplaceSecret(namespace, id, ciphertext, keyID)
}

// RetrieveSecret delegates to [Tx.OnRetrieveSecret].
func (t *Tx) RetrieveSecret(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
	t.incCall("RetrieveSecret")
	mustOn("OnRetrieveSecret", t.OnRetrieveSecret)
	return t.OnRetrieveSecret(namespace, id)
}

// DeleteSecret delegates to [Tx.OnDeleteSecret].
func (t *Tx) DeleteSecret(namespace string, id ulid.ULID) error {
	t.incCall("DeleteSecret")
	mustOn("OnDeleteSecret", t.OnDeleteSecret)
	return t.OnDeleteSecret(namespace, id)
}

// CompareAndSwapSecret delegates to [Tx.OnCompareAndSwapSecret].
func (t *Tx) CompareAndSwapSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error {
	t.incCall("CompareAndSwapSecret")
	mustOn("OnCompareAndSwapSecret", t.OnCompareAndSwapSecret)
	return t.OnCompareAndSwapSecret(namespace, id, oldCipher, newCipher, newKeyID)
}

// ListSecrets delegates to [Tx.OnListSecrets].
func (t *Tx) ListSecrets(cursor *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
	t.incCall("ListSecrets")
	mustOn("OnListSecrets", t.OnListSecrets)
	return t.OnListSecrets(cursor)
}

// CountSecrets delegates to [Tx.OnCountSecrets].
func (t *Tx) CountSecrets(cursor *models.CofferSecretCursor) (int64, error) {
	t.incCall("CountSecrets")
	mustOn("OnCountSecrets", t.OnCountSecrets)
	return t.OnCountSecrets(cursor)
}

//=============================================================================
// CofferSecret Store methods
//=============================================================================

// CreateSecret delegates to [Store.OnCreateSecret].
func (s *Store) CreateSecret(ctx context.Context, row *models.CofferSecret) error {
	s.incCall("CreateSecret")
	fn, _ := s.takeOn("OnCreateSecret").(func(context.Context, *models.CofferSecret) error)
	mustOn("OnCreateSecret", fn)
	return fn(ctx, row)
}

// ReplaceSecret delegates to [Store.OnReplaceSecret].
func (s *Store) ReplaceSecret(ctx context.Context, namespace string, id ulid.ULID, ciphertext, keyID []byte) error {
	s.incCall("ReplaceSecret")
	fn, _ := s.takeOn("OnReplaceSecret").(func(context.Context, string, ulid.ULID, []byte, []byte) error)
	mustOn("OnReplaceSecret", fn)
	return fn(ctx, namespace, id, ciphertext, keyID)
}

// RetrieveSecret delegates to [Store.OnRetrieveSecret].
func (s *Store) RetrieveSecret(ctx context.Context, namespace string, id ulid.ULID) (*models.CofferSecret, error) {
	s.incCall("RetrieveSecret")
	fn, _ := s.takeOn("OnRetrieveSecret").(func(context.Context, string, ulid.ULID) (*models.CofferSecret, error))
	mustOn("OnRetrieveSecret", fn)
	return fn(ctx, namespace, id)
}

// DeleteSecret delegates to [Store.OnDeleteSecret].
func (s *Store) DeleteSecret(ctx context.Context, namespace string, id ulid.ULID) error {
	s.incCall("DeleteSecret")
	fn, _ := s.takeOn("OnDeleteSecret").(func(context.Context, string, ulid.ULID) error)
	mustOn("OnDeleteSecret", fn)
	return fn(ctx, namespace, id)
}

// CompareAndSwapSecret delegates to [Store.OnCompareAndSwapSecret].
func (s *Store) CompareAndSwapSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error {
	s.incCall("CompareAndSwapSecret")
	fn, _ := s.takeOn("OnCompareAndSwapSecret").(func(context.Context, string, ulid.ULID, []byte, []byte, []byte) error)
	mustOn("OnCompareAndSwapSecret", fn)
	return fn(ctx, namespace, id, oldCipher, newCipher, newKeyID)
}

// ListSecrets delegates to [Store.OnListSecrets].
func (s *Store) ListSecrets(ctx context.Context, cursor *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
	s.incCall("ListSecrets")
	fn, _ := s.takeOn("OnListSecrets").(func(context.Context, *models.CofferSecretCursor) (*models.CofferSecretPage, error))
	mustOn("OnListSecrets", fn)
	return fn(ctx, cursor)
}

// CountSecrets delegates to [Store.OnCountSecrets].
func (s *Store) CountSecrets(ctx context.Context, cursor *models.CofferSecretCursor) (int64, error) {
	s.incCall("CountSecrets")
	fn, _ := s.takeOn("OnCountSecrets").(func(context.Context, *models.CofferSecretCursor) (int64, error))
	mustOn("OnCountSecrets", fn)
	return fn(ctx, cursor)
}
