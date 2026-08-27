package oauth_test

import (
	"context"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

// Verifies that replacing a confidential client with a public client clears
// its secret, token, and pending-flow verifier in the same transaction while
// retaining usable non-secret configuration.
func (s *oauthSuite) TestSaveClientGrantConfidentialToPublicIsAtomic() {
	// Define the confidential client and owner grant that will be replaced.
	ctx := context.Background()
	ownerID := ulid.MakeSecure()
	client := storeoauth.ClientRecord{
		ID: ulid.MakeSecure(),
		Key: storeoauth.ClientKey{
			Issuer:       "https://issuer.example",
			ClientID:     "client-id",
			Registration: types.RegistrationTypeManual,
		},
		AuthorizationEndpoint:   "https://issuer.example/authorize",
		TokenEndpoint:           "https://issuer.example/token",
		TokenEndpointAuthMethod: types.TokenEndpointAuthMethodBasic,
		Scopes:                  []string{"mcp.read"},
	}
	grant := storeoauth.GrantRecord{
		ID: ulid.MakeSecure(),
		Key: storeoauth.GrantKey{
			OwnerKind: types.OwnerKindIntegration,
			OwnerID:   ownerID,
			Resource:  "https://mcp.example",
		},
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
		Scopes:        []string{"mcp.read"},
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		// Persist the starting confidential configuration and an access token,
		// then retain their encrypted references for deletion checks.
		repository := storeoauth.NewRepository(tx.Tx)
		require.NoError(s.T(), repository.SaveClientGrant(ctx, client,
			storeoauth.ClientSecretMaterial{ClientSecret: "confidential-secret"}, grant))
		require.NoError(s.T(), repository.SaveGrantToken(ctx, grant.Key, &oauth2.Token{
			AccessToken: "access-token",
			Expiry:      time.Now().Add(time.Hour),
		}))

		storedClient, err := repository.LoadClientByID(ctx, client.ID)
		require.NoError(s.T(), err)
		oldClientSecret := storedClient.ClientSecretRef
		storedGrant, err := repository.LoadGrant(ctx, grant.Key)
		require.NoError(s.T(), err)
		oldToken := storedGrant.TokenRef

		// Add an awaiting browser flow with encrypted PKCE material so the
		// incompatible replacement has pending state to invalidate.
		flow := storeoauth.FlowRecord{
			ID:            ulid.MakeSecure(),
			Owner:         grant.Key,
			OAuthClientID: client.ID,
			FlowKind:      types.FlowKindCode,
			GrantType:     types.GrantTypeAuthorizationCode,
			StateHash:     []byte("state"),
			CodeVerifier:  "verifier",
			RedirectURL:   "https://endeavor.example/v2/oauth/callback",
			Status:        types.FlowAwaiting,
			ExpiresAt:     time.Now().Add(time.Minute),
		}
		require.NoError(s.T(), repository.CreateFlow(ctx, flow))
		storedFlow, err := repository.LoadFlow(ctx, grant.Key, flow.ID)
		require.NoError(s.T(), err)
		oldVerifier := storedFlow.CodeVerifierSecretRef

		// Replace the same client with auth method "none" and no secret.
		publicClient := *storedClient
		publicClient.ClientSecretRef = ulid.NullULID{}
		publicClient.TokenEndpointAuthMethod = types.TokenEndpointAuthMethodNone
		require.NoError(s.T(), repository.SaveClientGrant(ctx, publicClient,
			storeoauth.ClientSecretMaterial{}, grant))

		// The client remains configured, but its old secret is no longer
		// referenced or readable.
		updatedClient, err := repository.LoadClientByID(ctx, client.ID)
		require.NoError(s.T(), err)
		require.False(s.T(), updatedClient.ClientSecretRef.Valid)
		_, err = repository.LoadClientSecret(ctx, oldClientSecret.ULID)
		require.Error(s.T(), err)

		// The incompatible grant has no token, and the superseded token secret
		// has been removed.
		updatedGrant, err := repository.LoadGrant(ctx, grant.Key)
		require.NoError(s.T(), err)
		require.False(s.T(), updatedGrant.TokenRef.Valid)
		_, err = repository.LoadToken(ctx, oldToken.ULID)
		require.Error(s.T(), err)

		// The pending flow is terminal with a safe code and no remaining PKCE
		// reference or encrypted verifier.
		updatedFlow, err := repository.LoadFlow(ctx, grant.Key, flow.ID)
		require.NoError(s.T(), err)
		require.Equal(s.T(), types.FlowFailed, updatedFlow.Status)
		require.Equal(s.T(), "oauth_configuration_changed", updatedFlow.Error)
		require.False(s.T(), updatedFlow.CodeVerifierSecretRef.Valid)
		_, err = repository.LoadCodeVerifier(ctx, oldVerifier.ULID)
		require.Error(s.T(), err)
		return nil
	}))
}

// Removing an obsolete resource grant deletes its token and invalidates
// pending flows while retaining the reusable client and client secret.
func (s *oauthSuite) TestDeleteGrantConfigurationRetainsClient() {
	// Define a shared confidential client and the obsolete owner/resource grant
	// that an integration endpoint change must remove.
	ctx := context.Background()
	client := storeoauth.ClientRecord{
		ID: ulid.MakeSecure(),
		Key: storeoauth.ClientKey{
			Issuer:       "https://issuer.example",
			ClientID:     "shared-client",
			Registration: types.RegistrationTypeManual,
		},
		AuthorizationEndpoint:   "https://issuer.example/authorize",
		TokenEndpoint:           "https://issuer.example/token",
		TokenEndpointAuthMethod: types.TokenEndpointAuthMethodBasic,
	}
	grant := storeoauth.GrantRecord{
		ID: ulid.MakeSecure(),
		Key: storeoauth.GrantKey{
			OwnerKind: types.OwnerKindIntegration,
			OwnerID:   ulid.MakeSecure(),
			Resource:  "https://old.example/mcp",
		},
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		// Persist the reusable client, its secret, and a token-bearing grant so
		// deletion must distinguish shared registration from owner state.
		repository := storeoauth.NewRepository(tx.Tx)
		require.NoError(s.T(), repository.SaveClientGrant(ctx, client,
			storeoauth.ClientSecretMaterial{ClientSecret: "shared-secret"}, grant))
		require.NoError(s.T(), repository.SaveGrantToken(ctx, grant.Key,
			&oauth2.Token{AccessToken: "old-token", Expiry: time.Now().Add(time.Hour)}))

		// Add an awaiting flow with encrypted PKCE material tied to the obsolete
		// resource so deletion also exercises pending-flow invalidation.
		flow := storeoauth.FlowRecord{
			ID:            ulid.MakeSecure(),
			Owner:         grant.Key,
			OAuthClientID: client.ID,
			FlowKind:      types.FlowKindCode,
			GrantType:     types.GrantTypeAuthorizationCode,
			StateHash:     []byte("old-resource-state"),
			CodeVerifier:  "old-resource-verifier",
			RedirectURL:   "https://endeavor.example/v2/oauth/callback",
			Status:        types.FlowAwaiting,
			ExpiresAt:     time.Now().Add(time.Minute),
		}
		require.NoError(s.T(), repository.CreateFlow(ctx, flow))

		// Remove the complete owner/resource configuration in one transaction.
		require.NoError(s.T(), repository.DeleteGrantConfiguration(ctx, grant.Key))

		// The obsolete grant is gone, while the reusable client and its secret
		// remain available for another owner or resource.
		_, err := repository.LoadGrant(ctx, grant.Key)
		require.ErrorIs(s.T(), err, errors.ErrNotFound)
		storedClient, err := repository.LoadClientByID(ctx, client.ID)
		require.NoError(s.T(), err)
		require.True(s.T(), storedClient.ClientSecretRef.Valid)
		require.Equal(s.T(), "shared-secret",
			mustLoadClientSecret(s.T(), repository, ctx, storedClient.ClientSecretRef.ULID))

		// The pending flow is terminal and no longer references its encrypted
		// verifier, preventing completion against the deleted grant.
		storedFlow, err := repository.LoadFlow(ctx, grant.Key, flow.ID)
		require.NoError(s.T(), err)
		require.Equal(s.T(), types.FlowFailed, storedFlow.Status)
		require.Equal(s.T(), "oauth_configuration_changed", storedFlow.Error)
		require.False(s.T(), storedFlow.CodeVerifierSecretRef.Valid)
		return nil
	}))
}

// Verifies that an error returned after replacement causes SQL and
// transaction-bound Coffer writes to roll back to the original secret.
func (s *oauthSuite) TestSaveClientGrantRollbackPreservesPreviousConfiguration() {
	// Persist one confidential client and grant as the committed baseline.
	ctx := context.Background()
	client := storeoauth.ClientRecord{
		ID: ulid.MakeSecure(),
		Key: storeoauth.ClientKey{
			Issuer:       "https://issuer.example",
			ClientID:     "client-id",
			Registration: types.RegistrationTypeManual,
		},
		AuthorizationEndpoint:   "https://issuer.example/authorize",
		TokenEndpoint:           "https://issuer.example/token",
		TokenEndpointAuthMethod: types.TokenEndpointAuthMethodBasic,
	}
	grant := storeoauth.GrantRecord{
		ID: ulid.MakeSecure(),
		Key: storeoauth.GrantKey{
			OwnerKind: types.OwnerKindIntegration,
			OwnerID:   ulid.MakeSecure(),
			Resource:  "https://mcp.example",
		},
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
	}
	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		return storeoauth.NewRepository(tx.Tx).SaveClientGrant(ctx, client,
			storeoauth.ClientSecretMaterial{ClientSecret: "original-secret"}, grant)
	}))

	// Rotate the secret inside a transaction, then force the transaction to
	// fail after all replacement writes have run.
	rollbackErr := errors.New("force rollback")
	err := s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		repository := storeoauth.NewRepository(tx.Tx)
		if err := repository.SaveClientGrant(ctx, client,
			storeoauth.ClientSecretMaterial{ClientSecret: "replacement-secret"}, grant); err != nil {
			return err
		}
		return rollbackErr
	})
	require.ErrorIs(s.T(), err, rollbackErr)

	// A fresh read transaction must still resolve the original secret rather
	// than the rolled-back replacement.
	require.NoError(s.T(), s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		repository := storeoauth.NewRepository(tx.Tx)
		stored, err := repository.LoadClientByID(ctx, client.ID)
		require.NoError(s.T(), err)
		require.Equal(s.T(), "original-secret",
			mustLoadClientSecret(s.T(), repository, ctx, stored.ClientSecretRef.ULID))
		return nil
	}))
}
