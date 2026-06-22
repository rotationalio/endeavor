package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// BAO
//=============================================================================

// TestBAOCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestBAOCRUDRoundTrip() {
	ctx := s.Context()

	bao := suite.NewBAO()
	require.NoError(s.T(), s.Store.CreateBAO(ctx, bao))
	require.False(s.T(), bao.ID.IsZero())

	rows, err := s.Store.ListBAOs(ctx, (&filter.Filter{}).Where("id", filter.Eq, bao.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualBAO(bao, rows[0]))

	retrieved, err := s.Store.RetrieveBAO(ctx, bao.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualBAO(bao, retrieved))

	suite.UpdateBAO(retrieved)
	require.NoError(s.T(), s.Store.UpdateBAO(ctx, retrieved))

	updated, err := s.Store.RetrieveBAO(ctx, bao.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualBAO(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteBAO(ctx, bao.ID))

	_, err = s.Store.RetrieveBAO(ctx, bao.ID)
	require.Error(s.T(), err)
}
