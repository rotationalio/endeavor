package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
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

	connected := suite.NewIntegration()
	connected.Status = enum.IntegrationStatusConnected
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, connected))

	pending := suite.NewIntegration()
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, pending))

	rows, err := s.Store.ListIntegrations(ctx, (&filter.Filter{}).
		Where("status", filter.Eq, enum.IntegrationStatusConnected))
	require.NoError(s.T(), err)
	require.NotEmpty(s.T(), rows)

	var found bool
	for _, row := range rows {
		require.Equal(s.T(), enum.IntegrationStatusConnected, row.Status)
		if row.ID == connected.ID {
			found = true
			require.True(s.T(), suite.EqualIntegration(connected, row))
		}
		require.NotEqual(s.T(), pending.ID, row.ID)
	}
	require.True(s.T(), found, "created connected integration not in filtered list")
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
// TODO: implement when TaskVersionIntegration store can attach fixture integration before delete attempt.
func (s *storeSuite) TestIntegrationDeleteRestricted() {
	s.T().Skip("TODO: needs TaskVersionIntegration store to attach integration_id before delete attempt")
}

// TestIntegrationUpdateStatus verifies status-only update methods.
func (s *storeSuite) TestIntegrationUpdateStatus() {
	s.Run("UpdateIntegrationStatus", func() {
		s.T().Skip("TODO: implement UpdateIntegrationStatus")
	})

	s.Run("AtomicUpdateIntegrationStatus", func() {
		s.T().Skip("TODO: implement AtomicUpdateIntegrationStatus")
	})
}
