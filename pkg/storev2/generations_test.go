package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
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

// TestGenerationDeleteCascadesScores verifies child score rows are removed when a
// generation is deleted (ON DELETE CASCADE on scores.generation_id).
func (s *storeSuite) TestGenerationDeleteCascadesScores() {
	ctx := s.Context()
	t := s.T()

	generation := suite.NewGeneration()
	generation.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, generation))

	score := suite.NewScore()
	score.GenerationID = generation.ID
	require.NoError(t, s.Store.CreateScore(ctx, score))

	require.NoError(t, s.Store.DeleteGeneration(ctx, generation.ID))

	_, err := s.Store.RetrieveScore(ctx, score.ReviewerID, score.GenerationID, score.MetricID)
	require.ErrorIs(t, err, tidal.ErrNotFound)
}
