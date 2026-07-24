package store_test

import (
	"fmt"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Credential
//=============================================================================

// TestProviderCredentialCRUDRoundTrip verifies create, retrieve, update, and delete through Store.
func (s *storeSuite) TestProviderCredentialCRUDRoundTrip() {
	ctx := s.Context()
	suffix := ulid.MakeSecure().String()

	provider := suite.NewProvider()
	provider.Name = fmt.Sprintf("Provider Credential CRUD %s", suffix)
	require.NoError(s.T(), s.Store.CreateProvider(ctx, provider))

	secret := suite.NewCofferSecret(ulid.MakeSecure())
	secret.Namespace = "provider-credential-crud"
	require.NoError(s.T(), s.Store.CreateCofferSecret(ctx, secret))

	row := &models.ProviderCredential{
		ProviderID: provider.ID,
		SecretID:   secret.ID,
		Name:       "Primary",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
		SelfHosted: true,
	}
	require.NoError(s.T(), s.Store.CreateProviderCredential(ctx, row))

	retrieved, err := s.Store.RetrieveProviderCredential(ctx, provider.ID, secret.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), row.Name, retrieved.Name)
	require.Equal(s.T(), row.AuthType, retrieved.AuthType)
	require.Equal(s.T(), row.IsDefault, retrieved.IsDefault)
	require.Equal(s.T(), row.SelfHosted, retrieved.SelfHosted)
	require.Equal(s.T(), types.StatusUnknown, retrieved.Status)

	retrieved.Name = "Secondary"
	retrieved.IsDefault = false
	retrieved.SelfHosted = false
	require.NoError(s.T(), s.Store.UpdateProviderCredential(ctx, retrieved))

	updated, err := s.Store.RetrieveProviderCredential(ctx, provider.ID, secret.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), "Secondary", updated.Name)
	require.False(s.T(), updated.IsDefault)
	require.False(s.T(), updated.SelfHosted)

	require.NoError(s.T(), s.Store.DeleteProviderCredential(ctx, provider.ID, secret.ID))

	_, err = s.Store.RetrieveProviderCredential(ctx, provider.ID, secret.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestSetDefaultProviderCredential verifies default credential promotion by provider.
func (s *storeSuite) TestSetDefaultProviderCredential() {
	ctx := s.Context()
	suffix := ulid.MakeSecure().String()

	provider := suite.NewProvider()
	provider.Name = fmt.Sprintf("Provider Credential Default %s", suffix)
	require.NoError(s.T(), s.Store.CreateProvider(ctx, provider))

	secretA := suite.NewCofferSecret(ulid.MakeSecure())
	secretA.Namespace = "provider-credential-default-a"
	require.NoError(s.T(), s.Store.CreateCofferSecret(ctx, secretA))

	secretB := suite.NewCofferSecret(ulid.MakeSecure())
	secretB.Namespace = "provider-credential-default-b"
	require.NoError(s.T(), s.Store.CreateCofferSecret(ctx, secretB))

	require.NoError(s.T(), s.Store.CreateProviderCredential(ctx, &models.ProviderCredential{
		ProviderID: provider.ID,
		SecretID:   secretA.ID,
		Name:       "Primary",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}))
	require.NoError(s.T(), s.Store.CreateProviderCredential(ctx, &models.ProviderCredential{
		ProviderID: provider.ID,
		SecretID:   secretB.ID,
		Name:       "Secondary",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  false,
	}))

	require.NoError(s.T(), s.Store.SetDefaultProviderCredential(ctx, provider.ID, secretB.ID))

	first, err := s.Store.RetrieveProviderCredential(ctx, provider.ID, secretA.ID)
	require.NoError(s.T(), err)
	require.False(s.T(), first.IsDefault)

	second, err := s.Store.RetrieveProviderCredential(ctx, provider.ID, secretB.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), second.IsDefault)
}

// TestUpdateProviderCredentialLastUsed verifies last_used updates by provider+secret key.
func (s *storeSuite) TestUpdateProviderCredentialLastUsed() {
	ctx := s.Context()
	suffix := ulid.MakeSecure().String()

	provider := suite.NewProvider()
	provider.Name = fmt.Sprintf("Provider Credential Last Used %s", suffix)
	require.NoError(s.T(), s.Store.CreateProvider(ctx, provider))

	secret := suite.NewCofferSecret(ulid.MakeSecure())
	secret.Namespace = "provider-credential-last-used"
	require.NoError(s.T(), s.Store.CreateCofferSecret(ctx, secret))

	require.NoError(s.T(), s.Store.CreateProviderCredential(ctx, &models.ProviderCredential{
		ProviderID: provider.ID,
		SecretID:   secret.ID,
		Name:       "Primary",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}))

	lastUsed := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	require.NoError(s.T(), s.Store.UpdateProviderCredentialLastUsed(ctx, provider.ID, secret.ID, lastUsed))

	retrieved, err := s.Store.RetrieveProviderCredential(ctx, provider.ID, secret.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), lastUsed, retrieved.LastUsed.Time())
}

// TestUpdateProviderCredentialStatus verifies status updates by provider+secret key.
func (s *storeSuite) TestUpdateProviderCredentialStatus() {
	ctx := s.Context()

	require.NoError(s.T(), s.Store.CreateProviderCredential(ctx, &models.ProviderCredential{
		ProviderID: suite.ProviderID,
		SecretID:   suite.CofferSecretID,
		Name:       "Primary",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
	}))

	require.NoError(s.T(), s.Store.UpdateProviderCredentialStatus(ctx, suite.ProviderID, suite.CofferSecretID, types.StatusConnected))

	retrieved, err := s.Store.RetrieveProviderCredential(ctx, suite.ProviderID, suite.CofferSecretID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), types.StatusConnected, retrieved.Status)
}
