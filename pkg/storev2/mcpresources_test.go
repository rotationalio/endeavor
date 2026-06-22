package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCPResource
//=============================================================================

// TestMCPResourceCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestMCPResourceCRUDRoundTrip() {
	ctx := s.Context()

	resource := suite.NewMCPResource()
	require.NoError(s.T(), s.Store.CreateMCPResource(ctx, resource))
	require.False(s.T(), resource.ID.IsZero())

	rows, err := s.Store.ListMCPResources(ctx, (&filter.Filter{}).Where("id", filter.Eq, resource.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMCPResource(resource, rows[0]))

	retrieved, err := s.Store.RetrieveMCPResource(ctx, resource.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMCPResource(resource, retrieved))

	suite.UpdateMCPResource(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPResource(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPResource(ctx, resource.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMCPResource(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteMCPResource(ctx, resource.ID))

	_, err = s.Store.RetrieveMCPResource(ctx, resource.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestMCPResourceMissingIntegration verifies create rejects a missing integration reference.
func (s *storeSuite) TestMCPResourceMissingIntegration() {
	resource := suite.NewMCPResource()
	resource.IntegrationID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateMCPResource(s.Context(), resource), terrors.ErrMissingReference)
}

// TestMCPResourceListByMimeType verifies list filters by mime_type.
func (s *storeSuite) TestMCPResourceListByMimeType() {
	ctx := s.Context()
	t := s.T()

	// Must match suite/testdata/*/list_mcpresources_by_mime_type.sql.
	plainResourceID, _ := ulid.UUID("00000000-0000-4000-8000-000000000046")
	jsonResourceID, _ := ulid.UUID("00000000-0000-4000-8000-000000000047")

	require.NoError(t, suite.ApplyFixture(ctx, s.DB, s.DSN().Provider, "list_mcpresources_by_mime_type.sql"))

	rows, err := s.Store.ListMCPResources(ctx, (&filter.Filter{}).
		Where("mime_type", filter.Eq, "text/plain"))
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	var found bool
	for _, row := range rows {
		require.Equal(t, "text/plain", row.MimeType)
		if row.ID == plainResourceID {
			found = true
			require.Equal(t, "List Filter Plain Resource", row.Name)
		}
		require.NotEqual(t, jsonResourceID, row.ID)
	}
	require.True(t, found, "list-filter plain resource not in filtered list")

	retrieved, err := s.Store.RetrieveMCPResource(ctx, jsonResourceID)
	require.NoError(t, err)
	require.Equal(t, "application/json", retrieved.MimeType)
}

// TestMCPResourceUpdatePreservesIntegrationID verifies update does not mutate integration_id.
func (s *storeSuite) TestMCPResourceUpdatePreservesIntegrationID() {
	ctx := s.Context()

	resource := suite.NewMCPResource()
	require.NoError(s.T(), s.Store.CreateMCPResource(ctx, resource))

	retrieved, err := s.Store.RetrieveMCPResource(ctx, resource.ID)
	require.NoError(s.T(), err)

	retrieved.IntegrationID = ulid.MakeSecure()
	suite.UpdateMCPResource(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPResource(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPResource(ctx, resource.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.IntegrationID, updated.IntegrationID)
}

// TestMCPResourceDeleteRestricted verifies a resource referenced by experiment_resources cannot be deleted.
func (s *storeSuite) TestMCPResourceDeleteRestricted() {
	ctx := s.Context()

	require.NoError(s.T(), s.Store.CreateExperimentResource(ctx, suite.NewExperimentResource()))
	require.ErrorIs(s.T(), s.Store.DeleteMCPResource(ctx, suite.MCPResourceID), terrors.ErrDeleteRestricted)
}
