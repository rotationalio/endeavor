package mock

// Callback delegates for [store.CofferStore] and [txn.CofferTxn] coffer_keys methods.
// Every method panics until the corresponding On* field is set; tests that need
// pre-wired list/retrieve callbacks can use [coffer.WireMockKeys].

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

//=============================================================================
// CofferKey Tx delegates
//=============================================================================

// CreateCofferKey delegates to [Tx.OnCreateCofferKey].
func (t *Tx) CreateCofferKey(row *models.CofferKey) error {
	t.incCall("CreateCofferKey")
	mustOn("OnCreateCofferKey", t.OnCreateCofferKey)
	return t.OnCreateCofferKey(row)
}

// ListCofferKeys delegates to [Tx.OnListCofferKeys].
func (t *Tx) ListCofferKeys() ([]*models.CofferKey, error) {
	t.incCall("ListCofferKeys")
	mustOn("OnListCofferKeys", t.OnListCofferKeys)
	return t.OnListCofferKeys()
}

// RetrieveCofferKey delegates to [Tx.OnRetrieveCofferKey].
func (t *Tx) RetrieveCofferKey(keyID []byte) (*models.CofferKey, error) {
	t.incCall("RetrieveCofferKey")
	mustOn("OnRetrieveCofferKey", t.OnRetrieveCofferKey)
	return t.OnRetrieveCofferKey(keyID)
}

// MarkCofferKeyRetired delegates to [Tx.OnMarkCofferKeyRetired].
func (t *Tx) MarkCofferKeyRetired(keyID []byte, retiredAt time.Time) error {
	t.incCall("MarkCofferKeyRetired")
	mustOn("OnMarkCofferKeyRetired", t.OnMarkCofferKeyRetired)
	return t.OnMarkCofferKeyRetired(keyID, retiredAt)
}

// LockCofferTables delegates to [Tx.OnLockCofferTables].
func (t *Tx) LockCofferTables() error {
	t.incCall("LockCofferTables")
	mustOn("OnLockCofferTables", t.OnLockCofferTables)
	return t.OnLockCofferTables()
}

//=============================================================================
// CofferKey Store delegates
//=============================================================================

// CreateCofferKey delegates to [Store.OnCreateCofferKey].
func (s *Store) CreateCofferKey(ctx context.Context, row *models.CofferKey) error {
	s.incCall("CreateCofferKey")
	fn, _ := s.takeOn("OnCreateCofferKey").(func(context.Context, *models.CofferKey) error)
	mustOn("OnCreateCofferKey", fn)
	return fn(ctx, row)
}

// ListCofferKeys delegates to [Store.OnListCofferKeys].
func (s *Store) ListCofferKeys(ctx context.Context) ([]*models.CofferKey, error) {
	s.incCall("ListCofferKeys")
	fn, _ := s.takeOn("OnListCofferKeys").(func(context.Context) ([]*models.CofferKey, error))
	mustOn("OnListCofferKeys", fn)
	return fn(ctx)
}

// RetrieveCofferKey delegates to [Store.OnRetrieveCofferKey].
func (s *Store) RetrieveCofferKey(ctx context.Context, keyID []byte) (*models.CofferKey, error) {
	s.incCall("RetrieveCofferKey")
	fn, _ := s.takeOn("OnRetrieveCofferKey").(func(context.Context, []byte) (*models.CofferKey, error))
	mustOn("OnRetrieveCofferKey", fn)
	return fn(ctx, keyID)
}
