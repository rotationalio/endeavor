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

	integration := suite.NewIntegration()
	integration.Status = enum.IntegrationStatusConnected
	require.NoError(s.T(), s.Store.CreateIntegration(ctx, integration))

	rows, err := s.Store.ListIntegrations(ctx, (&filter.Filter{}).
		Where("status", filter.Eq, enum.IntegrationStatusConnected).
		Where("id", filter.Eq, integration.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualIntegration(integration, rows[0]))
}

// TestIntegrationMissingUsage verifies create rejects a missing usage reference.
func (s *storeSuite) TestIntegrationMissingUsage() {
	integration := suite.NewIntegration()
	integration.UsageID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
	require.ErrorIs(s.T(), s.Store.CreateIntegration(s.Context(), integration), terrors.ErrMissingReference)
}

// TestIntegrationMissingCredentials verifies create rejects a missing credentials reference.
func (s *storeSuite) TestIntegrationMissingCredentials() {
	integration := suite.NewIntegration()
	integration.Credentials = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
	require.ErrorIs(s.T(), s.Store.CreateIntegration(s.Context(), integration), terrors.ErrMissingReference)
}
