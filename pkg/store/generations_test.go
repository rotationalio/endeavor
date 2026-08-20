package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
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

	rows, err := s.Store.ListGenerations(ctx, filter.Where("id", filter.Eq, generation.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), generation.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), generation.Equal(retrieved))

	suite.UpdateGeneration(retrieved)
	require.NoError(s.T(), s.Store.UpdateGeneration(ctx, retrieved))

	updated, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteGeneration(ctx, generation.ID))

	_, err = s.Store.RetrieveGeneration(ctx, generation.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// Test retrieving previous and next generations.
// Neighbors follow the generation list order (newest first): Previous is newer,
// Next is older.
func (s *storeSuite) TestGenerationRetrievePrevNext() {
	ctx := s.Context()
	t := s.T()

	experiment := suite.NewExperiment()
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))
	require.False(t, experiment.ID.IsZero())

	oldest := suite.NewGeneration()
	oldest.ReleaseID = ulid.NullULID{}
	oldest.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, oldest))
	require.False(t, oldest.ID.IsZero())

	prev, next, err := s.Store.RetrievePrevNextGenerations(ctx, oldest)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.Nil(t, next)

	middle := suite.NewGeneration()
	middle.ReleaseID = ulid.NullULID{}
	middle.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, middle))
	require.False(t, middle.ID.IsZero())

	// Oldest item: Next is disabled, Previous goes to the newer sibling.
	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, oldest)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(middle.ID))
	require.Nil(t, next)

	// Newest item: Previous is disabled, Next goes to the older sibling.
	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, middle)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(oldest.ID))

	newest := suite.NewGeneration()
	newest.ReleaseID = ulid.NullULID{}
	newest.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, newest))
	require.False(t, newest.ID.IsZero())

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, middle)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(newest.ID))
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(oldest.ID))

	// Ensure only immediate neighbors are retrieved.
	newerStill := suite.NewGeneration()
	newerStill.ReleaseID = ulid.NullULID{}
	newerStill.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, newerStill))
	require.False(t, newerStill.ID.IsZero())

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, middle)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(newest.ID))
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(oldest.ID))
}

// Test retrieving previous and next generations for release-parented (API) traffic.
func (s *storeSuite) TestGenerationRetrievePrevNextForRelease() {
	ctx := s.Context()
	t := s.T()

	release := suite.NewRelease()
	require.NoError(t, s.Store.CreateRelease(ctx, release))
	require.False(t, release.ID.IsZero())

	oldest := suite.NewGeneration()
	oldest.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
	oldest.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, oldest))

	prev, next, err := s.Store.RetrievePrevNextGenerations(ctx, oldest)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.Nil(t, next)

	middle := suite.NewGeneration()
	middle.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
	middle.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, middle))

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, oldest)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(middle.ID))
	require.Nil(t, next)

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, middle)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(oldest.ID))

	newest := suite.NewGeneration()
	newest.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
	newest.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, newest))

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, middle)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(newest.ID))
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(oldest.ID))
}

// TestGenerationDeleteCascadesScores verifies child score rows are removed when a
// generation is deleted (ON DELETE CASCADE on scores.generation_id).
func (s *storeSuite) TestGenerationDeleteCascadesScores() {
	ctx := s.Context()
	t := s.T()

	s.applyTestFixture("generation_cascade_scores.sql")
	require.NoError(t, s.Store.DeleteGeneration(ctx, testdata.GenerationCascadeID))

	_, err := s.Store.RetrieveScore(ctx, suite.UserAID, testdata.GenerationCascadeID, suite.MetricID)
	require.ErrorIs(t, err, tidal.ErrNotFound)
}
