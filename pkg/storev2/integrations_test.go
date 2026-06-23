package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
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

	rows, err := s.Store.ListIntegrations(ctx, (&filter.Filter{}).Where("id", filter.Eq, integration.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualIntegration(integration, rows[0]))

	retrieved, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualIntegration(integration, retrieved))

	suite.UpdateIntegration(retrieved)
	require.NoError(s.T(), s.Store.UpdateIntegration(ctx, retrieved))

	updated, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualIntegration(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteIntegration(ctx, integration.ID))

	_, err = s.Store.RetrieveIntegration(ctx, integration.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestIntegrationCreateDefaultStatus verifies create assigns pending when status is unknown.
func (s *storeSuite) TestIntegrationCreateDefaultStatus() {
	ctx := s.Context()

	integration := suite.NewIntegration()
	integration.Status = enum.IntegrationStatusUnknown
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))

	retrieved, err := s.Store.RetrieveIntegration(ctx, integration.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), enum.IntegrationStatusPending, retrieved.Status)
}

// TestIntegrationListByStatus verifies list filters by persisted status.
func (s *storeSuite) TestIntegrationListByStatus() {
	ctx := s.Context()
	t := s.T()

	// Must match suite/testdata/*/list_integrations_by_status.sql.
	connectedID, _ := ulid.UUID("00000000-0000-4000-8000-000000000048")
	pendingID, _ := ulid.UUID("00000000-0000-4000-8000-000000000049")

	require.NoError(t, suite.ApplyFixture(ctx, s.DB, s.DSN().Provider, "list_integrations_by_status.sql"))

	rows, err := s.Store.ListIntegrations(ctx, (&filter.Filter{}).
		Where("status", filter.Eq, enum.IntegrationStatusConnected))
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	var found bool
	for _, row := range rows {
		require.Equal(t, enum.IntegrationStatusConnected, row.Status)
		if row.ID == connectedID {
			found = true
			require.Equal(t, "List Filter Connected Integration", row.Name)
		}
		require.NotEqual(t, pendingID, row.ID)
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
		require.ErrorIs(t, s.Store.CreateIntegration(ctx, integration), terrors.ErrMissingReference)
	})

	s.Run("missing credentials", func() {
		integration := suite.NewIntegration()
		integration.Credentials = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
		require.ErrorIs(t, s.Store.CreateIntegration(ctx, integration), terrors.ErrMissingReference)
	})
}

// TestIntegrationDeleteRestricted verifies an integration referenced by task_version_integrations cannot be deleted.
func (s *storeSuite) TestIntegrationDeleteRestricted() {
	ctx := s.Context()

	require.NoError(s.T(), s.Store.CreateTaskVersionIntegration(ctx, suite.NewTaskVersionIntegration()))
	require.ErrorIs(s.T(), s.Store.DeleteIntegration(ctx, suite.IntegrationID), terrors.ErrDeleteRestricted)
}

// TestIntegrationUpdateStatus verifies status-only update methods.
func (s *storeSuite) TestIntegrationUpdateStatus() {
	ctx := s.Context()
	t := s.T()

	s.Run("UpdateIntegrationStatus", func() {
		require.NoError(t, s.Store.UpdateIntegrationStatus(ctx, suite.IntegrationID, enum.IntegrationStatusConnected))

		retrieved, err := s.Store.RetrieveIntegration(ctx, suite.IntegrationID)
		require.NoError(t, err)
		require.Equal(t, enum.IntegrationStatusConnected, retrieved.Status)
	})

	s.Run("AtomicUpdateIntegrationStatus", func() {
		require.NoError(t, s.Store.AtomicUpdateIntegrationStatus(ctx, suite.IntegrationID,
			enum.IntegrationStatusConnected, enum.IntegrationStatusPending))

		retrieved, err := s.Store.RetrieveIntegration(ctx, suite.IntegrationID)
		require.NoError(t, err)
		require.Equal(t, enum.IntegrationStatusPending, retrieved.Status)
	})

	s.Run("AtomicUpdateIntegrationStatusCASFailed", func() {
		err := s.Store.AtomicUpdateIntegrationStatus(ctx, suite.IntegrationID,
			enum.IntegrationStatusConnected, enum.IntegrationStatusPending)
		require.ErrorIs(t, err, eerrors.ErrCASFailed)
	})
}
