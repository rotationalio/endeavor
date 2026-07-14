package store_test

import (
	"github.com/stretchr/testify/require"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/endeavor/pkg/storev2/suite/testdata"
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
	require.True(s.T(), tool.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), tool.Equal(retrieved))

	suite.UpdateMCPTool(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPTool(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteMCPTool(ctx, tool.ID))

	_, err = s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestMCPToolCreateValidation verifies create rejects missing foreign keys.
func (s *storeSuite) TestMCPToolCreateValidation() {
	ctx := s.Context()
	t := s.T()

	s.Run("missing integration", func() {
		tool := suite.NewMCPTool()
		tool.IntegrationID = ulid.MakeSecure()
		require.ErrorIs(t, s.Store.CreateMCPTool(ctx, tool), terrors.ErrMissingReference)
	})

	s.Run("missing input schema", func() {
		tool := suite.NewMCPTool()
		tool.InputSchemaID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
		require.ErrorIs(t, s.Store.CreateMCPTool(ctx, tool), terrors.ErrMissingReference)
	})
}

// TestMCPToolAssociations verifies schema and integration associations are loaded explicitly.
func (s *storeSuite) TestMCPToolAssociations() {
	ctx := s.Context()

	schema := suite.NewSchema()
	require.NoError(s.T(), s.Store.CreateSchema(ctx, schema))
	outputSchema := suite.NewSchema()
	outputSchema.Name = "Output Conformance Schema"
	require.NoError(s.T(), s.Store.CreateSchema(ctx, outputSchema))

	tool := suite.NewMCPTool()
	tool.InputSchemaID = ulid.NullULID{ULID: schema.ID, Valid: true}
	tool.OutputSchemaID = ulid.NullULID{ULID: outputSchema.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateMCPTool(ctx, tool))

	tools, err := s.Store.ListMCPTools(
		ctx,
		(&filter.Filter{}).Where("id", filter.Eq, tool.ID),
	)
	require.NoError(s.T(), err)
	require.Len(s.T(), tools, 1)
	require.Nil(s.T(), tools[0].Integration)
	require.Nil(s.T(), tools[0].InputSchema)
	require.Nil(s.T(), tools[0].OutputSchema)

	retrieved, err := s.Store.RetrieveMCPTool(ctx, tool.ID)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), retrieved.Integration)
	require.Equal(s.T(), suite.IntegrationID, retrieved.Integration.ID)
	require.NotNil(s.T(), retrieved.InputSchema)
	require.Equal(s.T(), schema.ID, retrieved.InputSchema.ID)
	require.NotNil(s.T(), retrieved.OutputSchema)
	require.Equal(s.T(), outputSchema.ID, retrieved.OutputSchema.ID)

	require.NoError(s.T(), s.Store.WithReadOnly(ctx, func(tx *store.Txn) error {
		cursor, err := tx.ListMCPTools((&filter.Filter{}).Where("id", filter.Eq, tool.ID))
		if err != nil {
			return err
		}
		defer cursor.CloseRows()

		tools, err := cursor.List()
		if err != nil {
			return err
		}
		require.Len(s.T(), tools, 1)
		if err = tx.LoadMCPToolAssociations(tools, nil); err != nil {
			return err
		}
		require.NotNil(s.T(), tools[0].Integration)
		require.Equal(s.T(), suite.IntegrationID, tools[0].Integration.ID)
		require.NotNil(s.T(), tools[0].InputSchema)
		require.Equal(s.T(), schema.ID, tools[0].InputSchema.ID)
		require.NotNil(s.T(), tools[0].OutputSchema)
		require.Equal(s.T(), outputSchema.ID, tools[0].OutputSchema.ID)
		return nil
	}))
}

// TestMCPToolSchemaDeleteRestricted verifies a schema referenced by a tool cannot be deleted.
func (s *storeSuite) TestMCPToolSchemaDeleteRestricted() {
	ctx := s.Context()

	s.applyTestFixture("mcptool_schema_delete_restricted.sql")
	require.ErrorIs(s.T(), s.Store.DeleteSchema(ctx, testdata.MCPToolSchemaDeleteRestrictedSchemaID), terrors.ErrDeleteRestricted)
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
func (s *storeSuite) TestMCPToolDeleteRestricted() {
	ctx := s.Context()

	require.NoError(s.T(), s.Store.CreateExperimentTool(ctx, suite.NewExperimentTool()))
	require.ErrorIs(s.T(), s.Store.DeleteMCPTool(ctx, suite.MCPToolID), terrors.ErrDeleteRestricted)
}
