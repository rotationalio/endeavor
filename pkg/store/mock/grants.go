package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/grants"
)

//===========================================================================
// GrantStore (test doubles)
//===========================================================================

// CreateGrant records a new grant row in tests.
func (s *Store) CreateGrant(ctx context.Context, in *grants.Grant) error {
	s.incCall("CreateGrant")
	fn, _ := s.takeOn("OnCreateGrant").(func(context.Context, *grants.Grant) error)
	mustOn("OnCreateGrant", fn)
	return fn(ctx, in)
}

// RedeemGrant simulates grant redemption in tests.
func (s *Store) RedeemGrant(ctx context.Context, raw string) (*grants.Redemption, error) {
	s.incCall("RedeemGrant")
	fn, _ := s.takeOn("OnRedeemGrant").(func(context.Context, string) (*grants.Redemption, error))
	mustOn("OnRedeemGrant", fn)
	return fn(ctx, raw)
}
