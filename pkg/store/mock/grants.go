package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

//===========================================================================
// GrantTxn (test doubles)
//===========================================================================

// CreateGrant delegates to [Tx.OnCreateGrant].
func (t *Tx) CreateGrant(in *models.Grant) error {
	t.incCall("CreateGrant")
	mustOn("OnCreateGrant", t.OnCreateGrant)
	return t.OnCreateGrant(in)
}

// RedeemGrant delegates to [Tx.OnRedeemGrant].
func (t *Tx) RedeemGrant(raw string) (*models.Redemption, error) {
	t.incCall("RedeemGrant")
	mustOn("OnRedeemGrant", t.OnRedeemGrant)
	return t.OnRedeemGrant(raw)
}

//===========================================================================
// GrantStore (test doubles)
//===========================================================================

// CreateGrant records a new grant row in tests.
func (s *Store) CreateGrant(ctx context.Context, in *models.Grant) error {
	s.incCall("CreateGrant")
	fn, _ := s.takeOn("OnCreateGrant").(func(context.Context, *models.Grant) error)
	mustOn("OnCreateGrant", fn)
	return fn(ctx, in)
}

// RedeemGrant simulates grant redemption in tests.
func (s *Store) RedeemGrant(ctx context.Context, raw string) (*models.Redemption, error) {
	s.incCall("RedeemGrant")
	fn, _ := s.takeOn("OnRedeemGrant").(func(context.Context, string) (*models.Redemption, error))
	mustOn("OnRedeemGrant", fn)
	return fn(ctx, raw)
}
