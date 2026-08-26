package oauth_test

import (
	"context"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
)

// Client CRUD covers encrypted secret storage, secret replacement, and
// deletion cleanup through the repository.
func (s *oauthSuite) TestClientRoundTripAndSecretRotation() {
	// Arrange a client registration with one manual credential.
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
		Scopes:                  []string{"openid"},
	}
	grant := storeoauth.GrantRecord{
		Key: storeoauth.GrantKey{
			OwnerKind: types.OwnerKindIntegration,
			OwnerID:   ulid.MakeSecure(),
			Resource:  "https://resource.example",
		},
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
		Scopes:        []string{"openid"},
	}

	require.NoError(s.T(), s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		repository := storeoauth.NewRepository(tx.Tx)

		// Create the registration and verify both metadata and secret retrieval.
		// The first save creates the database row and an encrypted Coffer secret.
		require.NoError(s.T(), repository.SaveClientGrant(ctx, client, storeoauth.ClientSecretMaterial{
			ClientSecret: "first-secret",
		}, grant))
		loaded, err := repository.LoadClient(ctx, client.Key)
		require.NoError(s.T(), err)
		require.Equal(s.T(), client.Key, loaded.Key)
		require.Equal(s.T(), "first-secret", mustLoadClientSecret(s.T(), repository, ctx, loaded.ClientSecretRef.ULID))
		oldSecret := loaded.ClientSecretRef

		// Updating the same client must replace the secret reference rather than
		// leaving the old credential reachable.
		require.NoError(s.T(), repository.SaveClientGrant(ctx, client, storeoauth.ClientSecretMaterial{
			ClientSecret: "second-secret",
		}, grant))
		updated, err := repository.LoadClientByID(ctx, client.ID)
		require.NoError(s.T(), err)
		require.NotEqual(s.T(), oldSecret, updated.ClientSecretRef)
		require.Equal(s.T(), "second-secret", mustLoadClientSecret(s.T(), repository, ctx, updated.ClientSecretRef.ULID))
		_, err = credentials.Load(ctx, namespace.OAuthCredentials, oldSecret.ULID)
		require.Error(s.T(), err)

		// Save without new secret material and verify the current reference is
		// preserved.
		require.NoError(s.T(), repository.SaveClientGrant(
			ctx, *updated, storeoauth.ClientSecretMaterial{}, grant))
		preserved, err := repository.LoadClientByID(ctx, client.ID)
		require.NoError(s.T(), err)
		require.Equal(s.T(), updated.ClientSecretRef, preserved.ClientSecretRef)
		require.Equal(s.T(), "second-secret", mustLoadClientSecret(s.T(), repository, ctx, preserved.ClientSecretRef.ULID))

		// Delete the registration and verify its final secret is removed.
		// Deleting the client removes its final secret reference as well.
		require.NoError(s.T(), repository.DeleteGrant(ctx, grant.Key))
		require.NoError(s.T(), repository.DeleteClient(ctx, client.Key))
		_, err = repository.LoadClient(ctx, client.Key)
		require.ErrorIs(s.T(), err, errors.ErrNotFound)
		_, err = credentials.Load(ctx, namespace.OAuthCredentials, updated.ClientSecretRef.ULID)
		require.Error(s.T(), err)
		return nil
	}))
}
