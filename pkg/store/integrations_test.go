package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Integration
//=============================================================================

// TestIntegrationCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestIntegrationCRUDRoundTrip() {
	ctx := s.Context()

	integration := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))
	require.False(s.T(), integration.ID.IsZero())

	rows, err := s.Store.ListIntegrations(ctx, filter.Where("id", filter.Eq, integration.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), integration.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), integration.Equal(retrieved))

	suite.UpdateIntegration(retrieved)
	require.NoError(s.T(), s.Store.UpdateIntegration(ctx, retrieved))

	updated, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteIntegration(ctx, integration.ID))

	_, err = s.Store.RetrieveIntegration(ctx, integration.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestIntegrationCreateDefaultStatus verifies create assigns pending when status is unknown.
func (s *storeSuite) TestIntegrationCreateDefaultStatus() {
	ctx := s.Context()

	integration := suite.NewIntegration()
	integration.Status = types.StatusUnknown
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))

	retrieved, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), types.StatusPending, retrieved.Status)
}

// TestIntegrationListByStatus verifies list filters by persisted status.
func (s *storeSuite) TestIntegrationListByStatus() {
	ctx := s.Context()
	t := s.T()

	s.applyTestFixture("list_integrations_by_status.sql")

	rows, err := s.Store.ListIntegrations(ctx, filter.Where("status", filter.Eq, types.StatusConnected))
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	var found bool
	for _, row := range rows {
		require.Equal(t, types.StatusConnected, row.Status)
		if row.ID == testdata.ListFilterConnectedIntegrationID {
			found = true
			require.Equal(t, "List Filter Connected Integration", row.Name)
		}
		require.NotEqual(t, testdata.ListFilterPendingIntegrationID, row.ID)
	}
	require.True(t, found, "list-filter connected integration not in filtered list")
}

// TestIntegrationMissingReference verifies create rejects missing foreign keys.
func (s *storeSuite) TestIntegrationMissingReference() {
	ctx := s.Context()
	t := s.T()

	s.Run("missing usage", func() {
		integration := suite.NewIntegration()
		integration.UsageID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
		require.ErrorIs(t, s.Store.CreateIntegration(ctx, integration), errors.TidalErrMissingReference)
	})

	s.Run("missing credentials", func() {
		integration := suite.NewIntegration()
		integration.Credentials = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
		require.ErrorIs(t, s.Store.CreateIntegration(ctx, integration), errors.TidalErrMissingReference)
	})
}

// TestIntegrationDeleteRestricted verifies promoting an Experiment with an
// MCP prompt creates a Release integration snapshot and prevents deletion of
// the referenced Integration.
func (s *storeSuite) TestIntegrationDeleteRestricted() {
	ctx := s.Context()

	experiment := suite.NewExperiment()
	experiment.TaskID = suite.TaskID
	experiment.ModelID = ulid.NullULID{ULID: suite.ModelID, Valid: true}
	require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))
	require.NoError(s.T(), s.Store.CreateExperimentPrompt(ctx, &models.ExperimentPrompt{
		ExperimentID: experiment.ID,
		PromptID:     suite.MCPPromptID,
	}))

	release := suite.NewRelease()
	release.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateRelease(ctx, release))
	require.ErrorIs(s.T(), s.Store.DeleteIntegration(ctx, suite.IntegrationID), errors.TidalErrDeleteRestricted)
}

// TestIntegrationUpdateStatus verifies status-only update methods.
func (s *storeSuite) TestIntegrationUpdateStatus() {
	ctx := s.Context()
	t := s.T()

	s.Run("UpdateIntegrationStatus", func() {
		require.NoError(t, s.Store.UpdateIntegrationStatus(ctx, suite.IntegrationID, types.StatusConnected))

		retrieved, err := s.Store.RetrieveIntegration(ctx, suite.IntegrationID)
		require.NoError(t, err)
		require.Equal(t, types.StatusConnected, retrieved.Status)
	})

	s.Run("AtomicUpdateIntegrationStatus", func() {
		require.NoError(t, s.Store.AtomicUpdateIntegrationStatus(ctx, suite.IntegrationID,
			types.StatusConnected, types.StatusPending))

		retrieved, err := s.Store.RetrieveIntegration(ctx, suite.IntegrationID)
		require.NoError(t, err)
		require.Equal(t, types.StatusPending, retrieved.Status)
	})

	s.Run("AtomicUpdateIntegrationStatusCASFailed", func() {
		err := s.Store.AtomicUpdateIntegrationStatus(ctx, suite.IntegrationID,
			types.StatusConnected, types.StatusPending)
		require.ErrorIs(t, err, errors.ErrCASFailed)
	})
}
