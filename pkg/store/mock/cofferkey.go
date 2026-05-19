package mock

// Callback-based test doubles for CofferKey store and transaction hooks.

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

//=============================================================================
// CofferKey Txn methods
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
func (t *Tx) RetrieveCofferKey(generation int) (*models.CofferKey, error) {
	t.incCall("RetrieveCofferKey")
	mustOn("OnRetrieveCofferKey", t.OnRetrieveCofferKey)
	return t.OnRetrieveCofferKey(generation)
}

// RetireCofferKey delegates to [Tx.OnRetireCofferKey].
func (t *Tx) RetireCofferKey(generation int, keyID []byte, retiredAt time.Time) error {
	t.incCall("RetireCofferKey")
	mustOn("OnRetireCofferKey", t.OnRetireCofferKey)
	return t.OnRetireCofferKey(generation, keyID, retiredAt)
}

//=============================================================================
// CofferKey Store methods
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
func (s *Store) RetrieveCofferKey(ctx context.Context, generation int) (*models.CofferKey, error) {
	s.incCall("RetrieveCofferKey")
	fn, _ := s.takeOn("OnRetrieveCofferKey").(func(context.Context, int) (*models.CofferKey, error))
	mustOn("OnRetrieveCofferKey", fn)
	return fn(ctx, generation)
}

// RetireCofferKey delegates to [Store.OnRetireCofferKey].
func (s *Store) RetireCofferKey(ctx context.Context, generation int, keyID []byte, retiredAt time.Time) error {
	s.incCall("RetireCofferKey")
	fn, _ := s.takeOn("OnRetireCofferKey").(func(context.Context, int, []byte, time.Time) error)
	mustOn("OnRetireCofferKey", fn)
	return fn(ctx, generation, keyID, retiredAt)
}
