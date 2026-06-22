package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// Environment
//=============================================================================

// TestEnvironmentCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestEnvironmentCRUDRoundTrip() {
	ctx := s.Context()

	environment := suite.NewEnvironment()
	require.NoError(s.T(), s.Store.CreateEnvironment(ctx, environment))
	require.False(s.T(), environment.ID.IsZero())

	rows, err := s.Store.ListEnvironments(ctx, (&filter.Filter{}).Where("id", filter.Eq, environment.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualEnvironment(environment, rows[0]))

	retrieved, err := s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualEnvironment(environment, retrieved))

	suite.UpdateEnvironment(retrieved)
	require.NoError(s.T(), s.Store.UpdateEnvironment(ctx, retrieved))

	updated, err := s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualEnvironment(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteEnvironment(ctx, environment.ID))

	_, err = s.Store.RetrieveEnvironment(ctx, environment.ID)
	require.Error(s.T(), err)
}
