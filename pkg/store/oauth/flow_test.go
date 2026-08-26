package oauth_test

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// PKCE verifier storage is encrypted and addressable through the durable flow
// record.
func (s *oauthSuite) TestFlowSecretRoundTrip() {
	ctx := context.Background()
	clientID := ulid.MakeSecure()
	owner := storeoauth.GrantKey{
		OwnerKind: types.OwnerKindIntegration,
		OwnerID:   ulid.MakeSecure(),
		Resource:  "mcp",
	}
	flow := storeoauth.FlowRecord{
		ID:               ulid.MakeSecure(),
		Owner:            owner,
		OAuthClientID:    clientID,
		FlowKind:         types.FlowKindCode,
		GrantType:        types.GrantTypeAuthorizationCode,
		StateHash:        []byte("flow-state"),
		CodeVerifier:     "pkce-verifier",
		RedirectURL:      "https://endeavor.example/callback",
		AuthorizationURL: "https://endeavor.example/authorize",
		Status:           types.FlowAwaiting,
		ExpiresAt:        time.Now().Add(10 * time.Minute),
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, clientID)
		require.NoError(s.T(), err)
		flow.OAuthClientID = client.ID
		repository := storeoauth.NewRepository(tx.Tx)

		// CreateFlow writes the verifier to Coffer and only its reference to SQL.
		require.NoError(s.T(), repository.CreateFlow(ctx, flow))
		loaded, err := repository.LoadFlow(ctx, owner, flow.ID)
		require.NoError(s.T(), err)
		require.True(s.T(), loaded.CodeVerifierSecretRef.Valid)
		require.Equal(s.T(), "pkce-verifier",
			mustLoadVerifier(s.T(), repository, ctx, loaded.CodeVerifierSecretRef.ULID))

		// Remove the flow reference before explicit cleanup.
		_, err = crud.OAuthFlows.Delete(tx.Tx, sql.Named("id", loaded.ID))
		require.NoError(s.T(), err)
		require.NoError(s.T(), repository.DeleteCodeVerifier(ctx, loaded.CodeVerifierSecretRef.ULID))
		_, err = repository.LoadCodeVerifier(ctx, loaded.CodeVerifierSecretRef.ULID)
		require.Error(s.T(), err)
		return nil
	}))
}

// A live awaiting flow transitions to completing and receives a bounded
// processing lease.
func (s *oauthSuite) TestClaimFlow_requiresLiveAwaitingFlow() {
	// Seed the flow in the same transaction used for the claim so the test
	// exercises the real CRUD model and backend implementation together.
	ctx := context.Background()
	stateHash := []byte("state-hash")
	flowID := ulid.MakeSecure()
	clientID := ulid.MakeSecure()
	row := &models.OAuthFlow{
		BaseModel:        tidal.BaseModel{ID: flowID},
		OwnerKind:        types.OwnerKindIntegration,
		OwnerID:          ulid.MakeSecure(),
		OAuthClientID:    clientID,
		Resource:         "mcp",
		FlowKind:         types.FlowKindUnknown,
		GrantType:        types.GrantTypeAuthorizationCode,
		StateHash:        stateHash,
		RedirectURL:      sql.NullString{String: "https://endeavor.example/callback", Valid: true},
		AuthorizationURL: sql.NullString{String: "https://issuer.example/authorize", Valid: true},
		Status:           types.FlowAwaiting,
		ExpiresAt:        time.Now().Add(10 * time.Minute),
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, clientID)
		require.NoError(s.T(), err)
		row.OAuthClientID = client.ID
		if _, err := crud.OAuthFlows.Create(tx, row); err != nil {
			return err
		}
		// Claiming should update the status while preserving the callback data.
		flow, err := storeoauth.NewRepository(tx.Tx).ClaimFlow(ctx, stateHash)
		require.NoError(s.T(), err)
		require.Equal(s.T(), types.FlowCompleting, flow.Status)
		require.NotZero(s.T(), flow.ClaimExpiresAt)
		return nil
	}))
}

// A group of workers races to claim one flow. The database must allow exactly
// one winner and reject every other claim without corrupting the row.
func (s *oauthSuite) TestClaimFlow_manyWorkersOneWinner() {
	const workers = 16
	ctx := context.Background()
	stateHash := []byte("worker-state")
	clientID := ulid.MakeSecure()
	row := &models.OAuthFlow{
		BaseModel:        tidal.BaseModel{ID: ulid.MakeSecure()},
		OwnerKind:        types.OwnerKindIntegration,
		OwnerID:          ulid.MakeSecure(),
		OAuthClientID:    clientID,
		Resource:         "mcp",
		FlowKind:         types.FlowKindUnknown,
		GrantType:        types.GrantTypeAuthorizationCode,
		StateHash:        stateHash,
		RedirectURL:      sql.NullString{String: "https://endeavor.example/callback", Valid: true},
		AuthorizationURL: sql.NullString{String: "https://issuer.example/authorize", Valid: true},
		Status:           types.FlowAwaiting,
		ExpiresAt:        time.Now().Add(10 * time.Minute),
	}

	// Commit the fixture before starting workers so every transaction races on
	// the same already-visible awaiting row.
	seed, err := s.store.Begin(ctx, nil)
	require.NoError(s.T(), err)
	client, err := createOAuthClient(seed, clientID)
	require.NoError(s.T(), err)
	row.OAuthClientID = client.ID
	_, err = crud.OAuthFlows.Create(seed, row)
	require.NoError(s.T(), err)
	require.NoError(s.T(), seed.Commit())

	type claimResult struct {
		flow *storeoauth.FlowRecord
		err  error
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
			flow, err := storeoauth.NewRepository(tx.Tx).ClaimFlow(ctx, stateHash)
			if err != nil {
				_ = tx.Rollback()
				results <- claimResult{err: err}
				return
			}
			if err = tx.Commit(); err != nil {
				results <- claimResult{err: err}
				return
			}
			results <- claimResult{flow: flow}
		}(worker)
	}

	// Release all workers together; the jitter makes the winner vary between
	// runs instead of baking a winner into the test.
	close(start)
	group.Wait()
	close(results)

	winners := 0
	losers := 0
	for result := range results {
		if result.err == nil {
			winners++
			require.Equal(s.T(), types.FlowCompleting, result.flow.Status)
			continue
		}
		require.ErrorContains(s.T(), result.err, "record not found")
		losers++
	}

	// Exactly one transaction may claim the row; every other worker must lose
	// cleanly with the normal unavailable-flow error.
	require.Equal(s.T(), 1, winners)
	require.Equal(s.T(), workers-1, losers)
}

// Overall flow expiry wins even though the row is still in awaiting status.
func (s *oauthSuite) TestClaimFlow_rejectsExpiredFlow() {
	ctx := context.Background()
	stateHash := []byte("expired-state")
	clientID := ulid.MakeSecure()
	row := &models.OAuthFlow{
		BaseModel:        tidal.BaseModel{ID: ulid.MakeSecure()},
		OwnerKind:        types.OwnerKindIntegration,
		OwnerID:          ulid.MakeSecure(),
		OAuthClientID:    clientID,
		Resource:         "mcp",
		FlowKind:         types.FlowKindUnknown,
		GrantType:        types.GrantTypeAuthorizationCode,
		StateHash:        stateHash,
		RedirectURL:      sql.NullString{String: "https://endeavor.example/callback", Valid: true},
		AuthorizationURL: sql.NullString{String: "https://issuer.example/authorize", Valid: true},
		Status:           types.FlowAwaiting,
		ExpiresAt:        time.Now().Add(-time.Minute),
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, clientID)
		require.NoError(s.T(), err)
		row.OAuthClientID = client.ID
		if _, err := crud.OAuthFlows.Create(tx, row); err != nil {
			return err
		}
		flow, err := storeoauth.NewRepository(tx.Tx).ClaimFlow(ctx, stateHash)
		// Expired authorization flows are not claimable, even though they still
		// carry the awaiting status.
		require.ErrorContains(s.T(), err, "record not found")
		require.Nil(s.T(), flow)
		return nil
	}))
}

// A flow can be claimed again when its previous completing lease has expired,
// as long as the flow's own authorization expiry has not passed. The new claim
// must receive a fresh processing lease.
func (s *oauthSuite) TestClaimFlow_reclaimsExpiredProcessingLease() {
	// Seed a flow whose overall authorization window is live but whose
	// previous processor's five-minute claim lease has expired.
	ctx := context.Background()
	stateHash := []byte("reclaim-state")
	clientID := ulid.MakeSecure()
	row := &models.OAuthFlow{
		BaseModel:      tidal.BaseModel{ID: ulid.MakeSecure()},
		OwnerKind:      types.OwnerKindIntegration,
		OwnerID:        ulid.MakeSecure(),
		OAuthClientID:  clientID,
		Resource:       "mcp",
		FlowKind:       types.FlowKindUnknown,
		GrantType:      types.GrantTypeAuthorizationCode,
		StateHash:      stateHash,
		Status:         types.FlowCompleting,
		ExpiresAt:      time.Now().Add(10 * time.Minute),
		ClaimedAt:      sql.NullTime{Time: time.Now().Add(-10 * time.Minute), Valid: true},
		ClaimExpiresAt: sql.NullTime{Time: time.Now().Add(-time.Minute), Valid: true},
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, clientID)
		require.NoError(s.T(), err)
		row.OAuthClientID = client.ID
		if _, err := crud.OAuthFlows.Create(tx, row); err != nil {
			return err
		}

		// ClaimFlow should take over the flow and assign a new future lease.
		flow, err := storeoauth.NewRepository(tx.Tx).ClaimFlow(ctx, stateHash)
		require.NoError(s.T(), err)
		require.Equal(s.T(), types.FlowCompleting, flow.Status)
		require.True(s.T(), flow.ClaimExpiresAt.After(time.Now()))
		return nil
	}))
}

// FinishFlow turns the completing flow into succeeded and clears its claim.
// CancelFlow turns the awaiting flow into canceled.
func (s *oauthSuite) TestFinishAndCancelFlow_clearPendingReferences() {
	ctx := context.Background()
	finishedID := ulid.MakeSecure()
	canceledID := ulid.MakeSecure()
	owner := storeoauth.GrantKey{
		OwnerKind: types.OwnerKindIntegration,
		OwnerID:   ulid.MakeSecure(),
		Resource:  "mcp",
	}
	finishedClientID := ulid.MakeSecure()
	finished := &models.OAuthFlow{
		BaseModel:      tidal.BaseModel{ID: finishedID},
		OwnerKind:      owner.OwnerKind,
		OwnerID:        owner.OwnerID,
		OAuthClientID:  finishedClientID,
		Resource:       owner.Resource,
		FlowKind:       types.FlowKindUnknown,
		GrantType:      types.GrantTypeAuthorizationCode,
		StateHash:      []byte("finish-state"),
		Status:         types.FlowCompleting,
		ExpiresAt:      time.Now().Add(10 * time.Minute),
		ClaimExpiresAt: sql.NullTime{Time: time.Now().Add(time.Minute), Valid: true},
	}
	canceled := *finished
	canceled.ID = canceledID
	canceled.StateHash = []byte("cancel-state")
	canceled.Status = types.FlowAwaiting

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		client, err := createOAuthClient(tx, finishedClientID)
		require.NoError(s.T(), err)
		finished.OAuthClientID = client.ID
		canceled.OAuthClientID = client.ID
		if _, err := crud.OAuthFlows.Create(tx, finished); err != nil {
			return err
		}
		if _, err := crud.OAuthFlows.Create(tx, &canceled); err != nil {
			return err
		}
		repository := storeoauth.NewRepository(tx.Tx)

		require.NoError(s.T(), repository.FinishFlow(ctx, finishedID, types.FlowSucceeded, ""))
		loaded, err := repository.LoadFlow(ctx, owner, finishedID)
		// Finishing records the terminal status and clears the processing lease
		// and any verifier reference.
		require.NoError(s.T(), err)
		require.Equal(s.T(), types.FlowSucceeded, loaded.Status)
		require.True(s.T(), loaded.ClaimExpiresAt.IsZero())
		require.False(s.T(), loaded.CodeVerifierSecretRef.Valid)

		require.NoError(s.T(), repository.CancelFlow(ctx, owner, canceledID))
		loaded, err = repository.LoadFlow(ctx, owner, canceledID)
		// Cancellation is allowed for the pending flow and records its terminal
		// canceled status.
		require.NoError(s.T(), err)
		require.Equal(s.T(), types.FlowCanceled, loaded.Status)
		return nil
	}))
}

// createOAuthClient adds the parent row required by the flow foreign key.
func createOAuthClient(tx *store.Txn, id ulid.ULID) (*models.OAuthClient, error) {
	repository := storeoauth.NewRepository(tx.Tx)
	client := storeoauth.ClientRecord{
		Key: storeoauth.ClientKey{
			Issuer:       "https://issuer.example",
			ClientID:     "client",
			Registration: types.RegistrationTypeManual,
		},
		AuthorizationEndpoint:   "https://issuer.example/authorize",
		TokenEndpoint:           "https://issuer.example/token",
		TokenEndpointAuthMethod: types.TokenEndpointAuthMethodBasic,
	}
	err := repository.SaveClientGrant(
		context.Background(),
		client,
		storeoauth.ClientSecretMaterial{},
		storeoauth.GrantRecord{
			Key: storeoauth.GrantKey{
				OwnerKind: types.OwnerKindIntegration,
				OwnerID:   ulid.MakeSecure(),
				Resource:  "https://resource.example",
			},
			OAuthClientID: client.ID,
			GrantType:     types.GrantTypeAuthorizationCode,
		},
	)
	if err != nil {
		return nil, err
	}
	loaded, err := repository.LoadClient(context.Background(), client.Key)
	if err != nil {
		return nil, err
	}
	return &models.OAuthClient{BaseModel: tidal.BaseModel{ID: loaded.ID}}, nil
}
