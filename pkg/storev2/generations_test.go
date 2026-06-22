package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// Generation
//=============================================================================

// TestGenerationCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestGenerationCRUDRoundTrip() {
	ctx := s.Context()

	generation := suite.NewGeneration()
	require.NoError(s.T(), s.Store.CreateGeneration(ctx, generation))
	require.False(s.T(), generation.ID.IsZero())

	rows, err := s.Store.ListGenerations(ctx, (&filter.Filter{}).Where("id", filter.Eq, generation.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualNullString(generation.Title, rows[0].Title))

	retrieved, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualNullString(generation.Title, retrieved.Title))

	suite.UpdateGeneration(retrieved)
	require.NoError(s.T(), s.Store.UpdateGeneration(ctx, retrieved))

	updated, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualNullString(retrieved.Title, updated.Title))

	require.NoError(s.T(), s.Store.DeleteGeneration(ctx, generation.ID))

	_, err = s.Store.RetrieveGeneration(ctx, generation.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestGenerationDeleteRestricted verifies a generation referenced by restrict FKs cannot be deleted.
// TODO: implement when a fixture row references generations with ON DELETE RESTRICT.
func (s *storeSuite) TestGenerationDeleteRestricted() {
	s.T().Skip("TODO: fixture generation references use ON DELETE SET NULL, not RESTRICT")
}
