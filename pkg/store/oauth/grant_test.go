package oauth_test

import (
	"context"
	"sync"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

// Saving a new token replaces the grant's encrypted token reference, keeps the
// new expiry, and removes the old secret.
func (s *oauthSuite) TestGrantTokenRotation() {
	// Start with a real grant that has no token yet.
	ctx := context.Background()
	key := storeoauth.GrantKey{
		OwnerKind: types.OwnerKindIntegration,
		OwnerID:   ulid.MakeSecure(),
		Resource:  "mcp",
	}
	row := &models.OAuthGrant{
		BaseModel:     tidal.BaseModel{ID: ulid.MakeSecure()},
		OwnerKind:     key.OwnerKind,
		OwnerID:       key.OwnerID,
		OAuthClientID: ulid.MakeSecure(),
		GrantType:     types.GrantTypeAuthorizationCode,
		Resource:      key.Resource,
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, row.OAuthClientID)
		if err != nil {
			return err
		}
		row.OAuthClientID = client.ID
		if _, err := crud.OAuthGrants.Create(tx, row); err != nil {
			return err
		}
		repository := storeoauth.NewRepository(tx.Tx)

		// Store the first token, then read it back through the grant reference.
		first := &oauth2.Token{AccessToken: "first-access", RefreshToken: "first-refresh", Expiry: time.Now().Add(time.Hour)}
		require.NoError(s.T(), repository.SaveGrantToken(ctx, key, first))
		grant, err := repository.LoadGrant(ctx, key)
		require.NoError(s.T(), err)
		oldSecret := grant.TokenRef
		loaded, err := repository.LoadToken(ctx, oldSecret.ULID)
		// The grant reference must point to a readable token with the same
		// access token that was saved.
		require.NoError(s.T(), err)
		require.Equal(s.T(), first.AccessToken, loaded.AccessToken)

		// Store a replacement token and inspect the updated grant.
		second := &oauth2.Token{AccessToken: "second-access", RefreshToken: "second-refresh", Expiry: time.Now().Add(2 * time.Hour)}
		require.NoError(s.T(), repository.SaveGrantToken(ctx, key, second))
		grant, err = repository.LoadGrant(ctx, key)
		require.NoError(s.T(), err)
		// Rotation must change the secret reference and keep the new expiry.
		require.NotEqual(s.T(), oldSecret, grant.TokenRef)
		// SQL timestamp columns intentionally have lower precision than Go's
		// clock. Compare the persisted value within that storage precision
		// instead of requiring the monotonic/nanosecond portions to match.
		require.WithinDuration(s.T(), second.Expiry, grant.TokenExpiry, time.Millisecond,
			"expected expiry %s, got %s", second.Expiry, grant.TokenExpiry)
		_, err = credentials.Load(ctx, namespace.OAuthCredentials, oldSecret.ULID)
		// The old secret must no longer be readable after rotation.
		require.Error(s.T(), err)

		// Delete the grant and verify its final token secret is cleaned up.
		currentSecret := grant.TokenRef
		require.NoError(s.T(), repository.DeleteGrant(ctx, key))
		_, err = repository.LoadGrant(ctx, key)
		require.ErrorIs(s.T(), err, errors.ErrNotFound)
		_, err = credentials.Load(ctx, namespace.OAuthCredentials, currentSecret.ULID)
		require.Error(s.T(), err)
		return nil
	}))
}

// A refresh lease allows only one caller to refresh a grant at a time. The
// caller that owns the lease must be able to release it, while stale callers
// must not be able to release a newer lease.
func (s *oauthSuite) TestClaimGrantRefresh_serializesAndReleasesLease() {
	// Start with a real grant that has no active lease.
	ctx := context.Background()
	key := storeoauth.GrantKey{
		OwnerKind: types.OwnerKindIntegration,
		OwnerID:   ulid.MakeSecure(),
		Resource:  "mcp",
	}
	row := &models.OAuthGrant{
		BaseModel:     tidal.BaseModel{ID: ulid.MakeSecure()},
		OwnerKind:     key.OwnerKind,
		OwnerID:       key.OwnerID,
		OAuthClientID: ulid.MakeSecure(),
		GrantType:     types.GrantTypeAuthorizationCode,
		Resource:      key.Resource,
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, row.OAuthClientID)
		if err != nil {
			return err
		}
		row.OAuthClientID = client.ID
		if _, err := crud.OAuthGrants.Create(tx, row); err != nil {
			return err
		}
		repository := storeoauth.NewRepository(tx.Tx)

		// The first caller should claim the unused grant.
		first, err := repository.ClaimGrantRefresh(ctx, key, time.Minute)
		require.NoError(s.T(), err)
		require.NotNil(s.T(), first)

		// A second caller must be blocked while the first lease is active.
		second, err := repository.ClaimGrantRefresh(ctx, key, time.Minute)
		require.NoError(s.T(), err)
		require.Nil(s.T(), second)

		// Releasing the first lease should make the grant available again.
		require.NoError(s.T(), repository.ReleaseGrantRefresh(ctx, key, first.ID))
		third, err := repository.ClaimGrantRefresh(ctx, key, time.Minute)
		// A new caller can claim the grant and receives a different lease ID.
		require.NoError(s.T(), err)
		require.NotNil(s.T(), third)
		require.NotEqual(s.T(), first.ID, third.ID)

		// The old lease ID must not release the newer caller's lease.
		require.ErrorIs(s.T(), repository.ReleaseGrantRefresh(ctx, key, first.ID), errors.ErrCASFailed)
		require.NoError(s.T(), repository.ReleaseGrantRefresh(ctx, key, third.ID))
		return nil
	}))
}

// A group of workers races to claim one refresh lease. The database must give
// the lease to exactly one worker and return no lease to the others.
func (s *oauthSuite) TestClaimGrantRefresh_manyWorkersOneWinner() {
	const workers = 16
	ctx := context.Background()
	key := storeoauth.GrantKey{
		OwnerKind: types.OwnerKindIntegration,
		OwnerID:   ulid.MakeSecure(),
		Resource:  "mcp",
	}
	row := &models.OAuthGrant{
		BaseModel:     tidal.BaseModel{ID: ulid.MakeSecure()},
		OwnerKind:     key.OwnerKind,
		OwnerID:       key.OwnerID,
		OAuthClientID: ulid.MakeSecure(),
		GrantType:     types.GrantTypeAuthorizationCode,
		Resource:      key.Resource,
	}

	// Commit the fixture before workers begin so every transaction sees the
	// same grant without sharing a transaction.
	seed, err := s.store.Begin(ctx, nil)
	require.NoError(s.T(), err)
	client, err := createOAuthClient(seed, row.OAuthClientID)
	require.NoError(s.T(), err)
	row.OAuthClientID = client.ID
	_, err = crud.OAuthGrants.Create(seed, row)
	require.NoError(s.T(), err)
	require.NoError(s.T(), seed.Commit())

	type claimResult struct {
		lease *storeoauth.RefreshLease
		err   error
	}
	results := make(chan claimResult, workers)
	start := make(chan struct{})
	var group sync.WaitGroup
	group.Add(workers)

	for worker := range workers {
		go func(worker int) {
			defer group.Done()
			<-start
			workerJitter(worker, 0)

			tx, err := s.store.Begin(ctx, nil)
			if err != nil {
				results <- claimResult{err: err}
				return
			}
			lease, err := storeoauth.NewRepository(tx.Tx).ClaimGrantRefresh(ctx, key, time.Minute)
			if err != nil {
				_ = tx.Rollback()
				results <- claimResult{err: err}
				return
			}
			if lease == nil {
				_ = tx.Rollback()
				results <- claimResult{}
				return
			}
			if err = tx.Commit(); err != nil {
				results <- claimResult{err: err}
				return
			}
			results <- claimResult{lease: lease}
		}(worker)
	}

	// Release all workers together and let the random jitter choose the winner.
	close(start)
	group.Wait()
	close(results)

	var winner *storeoauth.RefreshLease
	winners := 0
	losers := 0
	for result := range results {
		require.NoError(s.T(), result.err)
		if result.lease != nil {
			winners++
			require.Nil(s.T(), winner)
			winner = result.lease
			continue
		}
		losers++
	}

	// Exactly one worker owns the lease, and every other worker loses without
	// changing the grant's lease.
	require.NotNil(s.T(), winner)
	require.Equal(s.T(), 1, winners)
	require.Equal(s.T(), workers-1, losers)

	// Release the winner's lease through a separate transaction to prove the
	// stored lease can be cleaned up after the worker group finishes.
	release, err := s.store.Begin(ctx, nil)
	require.NoError(s.T(), err)
	require.NoError(s.T(), storeoauth.NewRepository(release.Tx).ReleaseGrantRefresh(ctx, key, winner.ID))
	require.NoError(s.T(), release.Commit())
}
