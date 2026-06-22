package store_test

import (
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider
//=============================================================================

// TestProviderRetrieveFixture verifies fixture rows are visible through the public store.
func (s *storeSuite) TestProviderListAndRetrieveFixture() {
	ctx := s.Context()

	// List providers; should only return the fixture provider.
	providers, err := s.Store.ListProviders(ctx, (&filter.Filter{}).Where("id", filter.Eq, suite.ProviderID))
	require.NoError(s.T(), err)
	require.Len(s.T(), providers, 1)
	require.Equal(s.T(), suite.ProviderID, providers[0].ID)
	require.Equal(s.T(), "Fixture Provider", providers[0].Name)
	require.Equal(s.T(), "fixture-provider", providers[0].Slug)

	// Retrieve provider; should return the fixture provider.
	provider, err := s.Store.RetrieveProvider(ctx, suite.ProviderID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.ProviderID, provider.ID)
	require.Equal(s.T(), "Fixture Provider", provider.Name)
	require.Equal(s.T(), "fixture-provider", provider.Slug)
}

// TestProviderCRUDRoundTrip verifies create, retrieve, update, and delete through Store.
func (s *storeSuite) TestProviderCRUDRoundTrip() {
	ctx := s.Context()
	suffix := ulid.MakeSecure().String()

	provider := &models.Provider{
		Name:         fmt.Sprintf("Store Provider %s", suffix),
		ProviderType: client.ProviderTypeOpenAI,
		Endpoint:     "https://example.com/api",
		APIType:      client.APITypeOpenAIChatCompletions,
		CatalogURL:   "https://example.com/catalog",
		AuthType:     client.AuthTypeAPIKey,
		Extra:        fields.NullJSONB{JSONB: fields.JSONB(`{"region":"us"}`), Valid: true},
	}

	// Basic CRUD round trip should succeed as expected.
	require.NoError(s.T(), s.Store.CreateProvider(ctx, provider))
	require.False(s.T(), provider.ID.IsZero())

	retrieved, err := s.Store.RetrieveProvider(ctx, provider.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), provider.Name, retrieved.Name)
	require.Equal(s.T(), provider.Slug, retrieved.Slug)

	retrieved.Name = "Updated Store Provider"
	retrieved.Link = sql.NullString{Valid: true, String: "https://example.com/docs"}
	require.NoError(s.T(), s.Store.UpdateProvider(ctx, retrieved))

	updated, err := s.Store.RetrieveProvider(ctx, provider.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), "Updated Store Provider", updated.Name)
	require.True(s.T(), updated.Link.Valid)

	require.NoError(s.T(), s.Store.DeleteProvider(ctx, provider.ID))

	_, err = s.Store.RetrieveProvider(ctx, provider.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestProviderDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestProviderDuplicateSlug() {
	ctx := s.Context()

	dup := suite.NewProvider()
	dup.Slug = "fixture-provider"
	require.ErrorIs(s.T(), s.Store.CreateProvider(ctx, dup), terrors.ErrAlreadyExists)
}

// TestProviderDeleteRestricted verifies a provider referenced by an environment cannot be deleted.
func (s *storeSuite) TestProviderDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteProvider(s.Context(), suite.ProviderID), terrors.ErrDeleteRestricted)
}
