package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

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
