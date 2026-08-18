package store_test

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider
//=============================================================================

// TestProviderCRUDRoundTrip verifies create, retrieve, update, and delete through Store.
func (s *storeSuite) TestProviderCRUDRoundTrip() {
	ctx := s.Context()
	suffix := ulid.MakeSecure().String()

	provider := &models.Provider{
		Name:         fmt.Sprintf("Store Provider %s", suffix),
		ProviderType: types.ProviderTypeOpenAI,
		Endpoint:     "https://example.com/api",
		APIType:      types.APITypeOpenAIChatCompletions,
		CatalogURL:   "https://example.com/catalog",
		ImagesURL:    "https://example.com/images",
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

// TestProviderDeleteCleansUpOrphanModels verifies that unreferenced provider
// models are deleted while models used by experiments are retained and restricted.
func (s *storeSuite) TestProviderDeleteCleansUpOrphanModels() {
	ctx := s.Context()

	provider := suite.NewProvider()
	require.NoError(s.T(), s.Store.CreateProvider(ctx, provider))

	orphan := suite.NewModel()
	orphan.ProviderID = ulid.NullULID{ULID: provider.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateModel(ctx, orphan))

	referenced := suite.NewModel()
	referenced.ProviderID = ulid.NullULID{ULID: provider.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateModel(ctx, referenced))

	experiment := suite.NewExperiment()
	experiment.ModelID = ulid.NullULID{ULID: referenced.ID, Valid: true}
	experiment.Name = fmt.Sprintf("Provider cleanup experiment %s", ulid.MakeSecure())
	require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))

	require.NoError(s.T(), s.Store.DeleteProvider(ctx, provider.ID))

	_, err := s.Store.RetrieveModel(ctx, orphan.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)

	retained, err := s.Store.RetrieveModel(ctx, referenced.ID)
	require.NoError(s.T(), err)
	require.False(s.T(), retained.ProviderID.Valid)
	require.True(s.T(), retained.Restricted)
}

// TestProviderDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestProviderDuplicateSlug() {
	ctx := s.Context()
	require := s.Require()

	dup := suite.NewProvider()
	dup.Slug = "fixture-provider"
	require.NoError(s.Store.CreateProvider(ctx, dup))
	require.NotEqual("fixture-provider", dup.Slug)
	require.Regexp("^fixture-provider-[a-zA-Z]{4}$", dup.Slug)
}

// TestProviderDeleteClearsEnvironmentProvider verifies deleting a provider
// clears the environment's optional default provider reference.
func (s *storeSuite) TestProviderDeleteClearsEnvironmentProvider() {
	ctx := s.Context()
	require.NoError(s.T(), s.Store.DeleteProvider(ctx, suite.ProviderID))

	environment, err := s.Store.RetrieveEnvironment(ctx, suite.EnvironmentID)
	require.NoError(s.T(), err)
	require.False(s.T(), environment.ProviderID.Valid)
}

// TestProviderExists verifies existence checks for known and unknown provider IDs.
func (s *storeSuite) TestProviderExists() {
	ctx := s.Context()
	require := s.Require()

	// A provider loaded by the base reference fixtures should exist.
	id, err := s.Store.ProviderExists(ctx, suite.ProviderID)
	require.NoError(err)
	require.Equal(suite.ProviderID, id)

	// A random ULID that was never created should not exist.
	_, err = s.Store.ProviderExists(ctx, ulid.MakeSecure())
	require.ErrorIs(err, tidal.ErrNotFound)
}

// TestUpdateProviderCatalogCached verifies catalog_cached updates by provider id.
func (s *storeSuite) TestUpdateProviderCatalogCached() {
	ctx := s.Context()

	cached := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	require.NoError(s.T(), s.Store.UpdateProviderCatalogCached(ctx, sql.Named("id", suite.ProviderID), cached))

	retrieved, err := s.Store.RetrieveProvider(ctx, suite.ProviderID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), cached, retrieved.CatalogCached.Time())
}

// TestSetDefaultProvider verifies global default provider promotion.
func (s *storeSuite) TestSetDefaultProvider() {
	ctx := s.Context()

	providerA := suite.NewProvider()
	providerA.Name = fmt.Sprintf("Default Provider A %s", ulid.MakeSecure())
	require.NoError(s.T(), s.Store.CreateProvider(ctx, providerA))

	providerB := suite.NewProvider()
	providerB.Name = fmt.Sprintf("Default Provider B %s", ulid.MakeSecure())
	require.NoError(s.T(), s.Store.CreateProvider(ctx, providerB))

	// With no default set, retrieval should report none configured.
	_, err := s.Store.RetrieveDefaultProvider(ctx)
	require.ErrorIs(s.T(), err, errors.ErrNoDefaultProvider)

	// Set provider A as the global default.
	require.NoError(s.T(), s.Store.SetDefaultProvider(ctx, providerA.ID))

	// Default should now be provider A.
	defaultProvider, err := s.Store.RetrieveDefaultProvider(ctx)
	require.NoError(s.T(), err)
	require.Equal(s.T(), providerA.ID, defaultProvider.ID)
	require.True(s.T(), defaultProvider.IsDefault)

	// Promote provider B by slug; this should clear A and make B the sole default.
	require.NoError(s.T(), s.Store.SetDefaultProvider(ctx, providerB.Slug))

	// Default should now be provider B.
	defaultProvider, err = s.Store.RetrieveDefaultProvider(ctx)
	require.NoError(s.T(), err)
	require.Equal(s.T(), providerB.ID, defaultProvider.ID)

	// Provider A should no longer be marked default.
	retrievedA, err := s.Store.RetrieveProvider(ctx, providerA.ID)
	require.NoError(s.T(), err)
	require.False(s.T(), retrievedA.IsDefault)
}
