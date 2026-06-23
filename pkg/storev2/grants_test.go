package store_test

import (
	"sync"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// Grant
//=============================================================================

// TestGrantCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestGrantCRUDRoundTrip() {
	ctx := s.Context()

	grant, _, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Hour, 2)
	require.NoError(s.T(), err)
	require.NoError(s.T(), s.Store.CreateGrant(ctx, grant))

	rows, err := s.Store.ListGrants(ctx, (&filter.Filter{}).Where("id", filter.Eq, grant.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), grant.ID, rows[0].ID)

	retrieved, err := s.Store.RetrieveGrant(ctx, grant.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.MediaID, retrieved.ResourceID)

	retrieved.UseCount = 1
	require.NoError(s.T(), s.Store.UpdateGrant(ctx, retrieved))

	updated, err := s.Store.RetrieveGrant(ctx, grant.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), 1, updated.UseCount)

	require.NoError(s.T(), s.Store.DeleteGrant(ctx, grant.ID))

	_, err = s.Store.RetrieveGrant(ctx, grant.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestGrantRedeemRoundTrip verifies a minted grant can be redeemed once.
func (s *storeSuite) TestGrantRedeemRoundTrip() {
	ctx := s.Context()

	grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Hour, 1)
	require.NoError(s.T(), err)
	require.NoError(s.T(), s.Store.CreateGrant(ctx, grant))

	redemption, err := s.Store.RedeemGrant(ctx, rawToken)
	require.NoError(s.T(), err)
	require.Equal(s.T(), grant.ID, redemption.GrantID)
	require.Equal(s.T(), enum.GrantKindMediaServe, redemption.ResourceType)
	require.Equal(s.T(), suite.MediaID, redemption.ResourceID)
	require.Equal(s.T(), 1, redemption.UseCount)

	_, err = s.Store.RetrieveGrant(ctx, grant.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestGrantRedeemMultiUse verifies partial redeems persist the row and the final redeem deletes it.
func (s *storeSuite) TestGrantRedeemMultiUse() {
	ctx := s.Context()
	t := s.T()

	grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Hour, 2)
	require.NoError(t, err)
	require.NoError(t, s.Store.CreateGrant(ctx, grant))

	first, err := s.Store.RedeemGrant(ctx, rawToken)
	require.NoError(t, err)
	require.Equal(t, 1, first.UseCount)

	stored, err := s.Store.RetrieveGrant(ctx, grant.ID)
	require.NoError(t, err)
	require.Equal(t, 1, stored.UseCount)

	second, err := s.Store.RedeemGrant(ctx, rawToken)
	require.NoError(t, err)
	require.Equal(t, 2, second.UseCount)

	_, err = s.Store.RetrieveGrant(ctx, grant.ID)
	require.ErrorIs(t, err, tidal.ErrNotFound)

	_, err = s.Store.RedeemGrant(ctx, rawToken)
	require.ErrorIs(t, err, eerrors.ErrGrantNotFound)
}

// TestGrantRedeemErrors verifies invalid, expired, and exhausted redeems fail.
func (s *storeSuite) TestGrantRedeemErrors() {
	ctx := s.Context()
	t := s.T()

	s.Run("invalid token", func() {
		_, err := s.Store.RedeemGrant(ctx, "not-a-token")
		require.ErrorIs(t, err, eerrors.ErrGrantTokenInvalid)
	})

	s.Run("expired grant", func() {
		grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Millisecond, 1)
		require.NoError(t, err)
		require.NoError(t, s.Store.CreateGrant(ctx, grant))

		time.Sleep(2 * time.Millisecond)

		_, err = s.Store.RedeemGrant(ctx, rawToken)
		require.ErrorIs(t, err, eerrors.ErrGrantExpired)
	})

	s.Run("exhausted grant", func() {
		grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Hour, 1)
		require.NoError(t, err)
		require.NoError(t, s.Store.CreateGrant(ctx, grant))

		_, err = s.Store.RedeemGrant(ctx, rawToken)
		require.NoError(t, err)

		_, err = s.Store.RedeemGrant(ctx, rawToken)
		require.ErrorIs(t, err, eerrors.ErrGrantNotFound)
	})

	s.Run("exhausted row still present", func() {
		grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Hour, 2)
		require.NoError(t, err)
		require.NoError(t, s.Store.CreateGrant(ctx, grant))

		grant.UseCount = 2
		require.NoError(t, s.Store.UpdateGrant(ctx, grant))

		_, err = s.Store.RedeemGrant(ctx, rawToken)
		require.ErrorIs(t, err, eerrors.ErrGrantExhausted)
	})

	s.Run("missing row with valid token", func() {
		_, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, time.Hour, 1)
		require.NoError(t, err)

		_, err = s.Store.RedeemGrant(ctx, rawToken)
		require.ErrorIs(t, err, eerrors.ErrGrantNotFound)
	})
}

// TestGrantRedeemSingleUseConcurrency verifies concurrent redeems cannot exceed max_uses.
func (s *storeSuite) TestGrantRedeemSingleUseConcurrency() {
	const workers = 256

	ctx := s.Context()
	t := s.T()

	grant, rawToken, err := models.NewGrant(enum.GrantKindMediaServe, suite.MediaID, 30*time.Minute, 1)
	require.NoError(t, err)
	require.NoError(t, s.Store.CreateGrant(ctx, grant))

	var wg sync.WaitGroup
	var okCount, failCount int
	var mu sync.Mutex

	for range workers {
		wg.Go(func() {
			_, err := s.Store.RedeemGrant(ctx, rawToken)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				okCount++
			} else {
				failCount++
			}
		})
	}

	wg.Wait()
	require.Equal(t, 1, okCount)
	require.Equal(t, workers-1, failCount)
}
