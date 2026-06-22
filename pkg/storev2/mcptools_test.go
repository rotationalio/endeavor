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
// MCPTool
//=============================================================================

// TestMCPToolCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestMCPToolCRUDRoundTrip() {
	ctx := s.Context()

	tool := suite.NewMCPTool()
	require.NoError(s.T(), s.Store.CreateMCPTool(ctx, tool))
	require.False(s.T(), tool.ID.IsZero())

	rows, err := s.Store.ListMCPTools(ctx, (&filter.Filter{}).Where("id", filter.Eq, tool.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMCPTool(tool, rows[0]))

	retrieved, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMCPTool(tool, retrieved))

	suite.UpdateMCPTool(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPTool(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMCPTool(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteMCPTool(ctx, tool.ID))

	_, err = s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestMCPToolMissingIntegration verifies create rejects a missing integration reference.
func (s *storeSuite) TestMCPToolMissingIntegration() {
	tool := suite.NewMCPTool()
	tool.IntegrationID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateMCPTool(s.Context(), tool), terrors.ErrMissingReference)
}

// TestMCPToolMissingInputSchema verifies create rejects a missing input schema reference.
func (s *storeSuite) TestMCPToolMissingInputSchema() {
	tool := suite.NewMCPTool()
	tool.InputSchema = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
	require.ErrorIs(s.T(), s.Store.CreateMCPTool(s.Context(), tool), terrors.ErrMissingReference)
}

// TestMCPToolSchemaDeleteRestricted verifies a schema referenced by a tool cannot be deleted.
func (s *storeSuite) TestMCPToolSchemaDeleteRestricted() {
	ctx := s.Context()

	schema := suite.NewSchema()
	require.NoError(s.T(), s.Store.CreateSchema(ctx, schema))

	tool := suite.NewMCPTool()
	tool.InputSchema = ulid.NullULID{ULID: schema.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateMCPTool(ctx, tool))

	require.ErrorIs(s.T(), s.Store.DeleteSchema(ctx, schema.ID), terrors.ErrDeleteRestricted)
}

// TestMCPToolUpdatePreservesIntegrationID verifies update does not mutate integration_id.
func (s *storeSuite) TestMCPToolUpdatePreservesIntegrationID() {
	ctx := s.Context()

	tool := suite.NewMCPTool()
	require.NoError(s.T(), s.Store.CreateMCPTool(ctx, tool))

	retrieved, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)

	retrieved.IntegrationID = ulid.MakeSecure()
	suite.UpdateMCPTool(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPTool(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.IntegrationID, updated.IntegrationID)
}

// TestMCPToolDeleteRestricted verifies a tool referenced by experiment_tools cannot be deleted.
// TODO: implement when ExperimentTool store can attach tool_id before delete attempt.
func (s *storeSuite) TestMCPToolDeleteRestricted() {
	s.T().Skip("TODO: needs ExperimentTool store to attach tool_id before delete attempt")
}
