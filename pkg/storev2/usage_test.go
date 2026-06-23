package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// Usage
//=============================================================================

// TestUsageCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestUsageCRUDRoundTrip() {
	ctx := s.Context()

	usage := suite.NewUsage()
	require.NoError(s.T(), s.Store.CreateUsage(ctx, usage))
	require.False(s.T(), usage.ID.IsZero())

	rows, err := s.Store.ListUsages(ctx, (&filter.Filter{}).Where("id", filter.Eq, usage.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualUsage(usage, rows[0]))

	retrieved, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualUsage(usage, retrieved))

	suite.UpdateUsage(retrieved)
	require.NoError(s.T(), s.Store.UpdateUsage(ctx, retrieved))

	updated, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualUsage(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteUsage(ctx, usage.ID))

	_, err = s.Store.RetrieveUsage(ctx, usage.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}
