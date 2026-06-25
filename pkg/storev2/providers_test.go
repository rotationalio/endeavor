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

// TestProviderExists verifies existence checks for known and unknown provider IDs.
func (s *storeSuite) TestProviderExists() {
	ctx := s.Context()
	require := s.Require()

	// A provider loaded by the base reference fixtures should exist.
	exists, err := s.Store.ProviderExists(ctx, suite.ProviderID)
	require.NoError(err)
	require.True(exists, "expected fixture provider to exist")

	// A random ULID that was never created should not exist.
	exists, err = s.Store.ProviderExists(ctx, ulid.MakeSecure())
	require.NoError(err)
	require.False(exists, "expected random provider id to not exist")
}
