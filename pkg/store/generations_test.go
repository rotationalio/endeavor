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

	inputMedia := suite.NewMedia()
	require.NoError(s.T(), s.Store.CreateMedia(ctx, inputMedia))
	require.False(s.T(), inputMedia.ID.IsZero())

	gm := suite.NewGenerationMedia()
	gm.GenerationID = generation.ID
	gm.MediaID = inputMedia.ID
	gm.IsOutput = false
	require.NoError(s.T(), s.Store.CreateGenerationMedia(ctx, gm))

	outputMedia := suite.NewMedia()
	require.NoError(s.T(), s.Store.CreateMedia(ctx, outputMedia))
	require.False(s.T(), outputMedia.ID.IsZero())

	gm = suite.NewGenerationMedia()
	gm.GenerationID = generation.ID
	gm.MediaID = outputMedia.ID
	gm.IsOutput = true
	require.NoError(s.T(), s.Store.CreateGenerationMedia(ctx, gm))

	rows, err := s.Store.ListGenerations(ctx, filter.Where("id", filter.Eq, generation.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), generation.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), generation.Equal(retrieved))

	// Ensure attachments are retrieved
	require.Len(s.T(), retrieved.InputAttachments, 1)
	require.True(s.T(), retrieved.InputAttachments[0].ID.Equals(inputMedia.ID))
	require.Len(s.T(), retrieved.OutputAttachments, 1)
	require.True(s.T(), retrieved.OutputAttachments[0].ID.Equals(outputMedia.ID))

	suite.UpdateGeneration(retrieved)
	require.NoError(s.T(), s.Store.UpdateGeneration(ctx, retrieved))

	updated, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteGeneration(ctx, generation.ID))

	_, err = s.Store.RetrieveGeneration(ctx, generation.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// Test retrieving previous and next generations
func (s *storeSuite) TestGenerationRetrievePrevNext() {
	ctx := s.Context()
	t := s.T()

	experiment := suite.NewExperiment()
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))
	require.False(t, experiment.ID.IsZero())

	// Simple case: there is one generation in the experiment.
	first := suite.NewGeneration()
	first.ReleaseID = ulid.NullULID{}
	first.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, first))
	require.False(t, first.ID.IsZero())

	prev, next, err := s.Store.RetrievePrevNextGenerations(ctx, first)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.Nil(t, next)

	// Retrieve next generation
	second := suite.NewGeneration()
	second.ReleaseID = ulid.NullULID{}
	second.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, second))
	require.False(t, second.ID.IsZero())

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, first)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(second.ID))
	require.Nil(t, next)

	// Retrieve previous generation
	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, second)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(first.ID))

	// Retrieve both previous and next generations
	third := suite.NewGeneration()
	third.ReleaseID = ulid.NullULID{}
	third.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, third))
	require.False(t, third.ID.IsZero())

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, second)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(third.ID))
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(first.ID))

	// Ensure only neighbors are retrieved for more than three generations
	fourth := suite.NewGeneration()
	fourth.ReleaseID = ulid.NullULID{}
	fourth.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: true}
	require.NoError(t, s.Store.CreateGeneration(ctx, fourth))
	require.False(t, fourth.ID.IsZero())

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, second)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(third.ID))
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(first.ID))
}

// Test retrieving previous and next generations for release-parented (API) traffic.
func (s *storeSuite) TestGenerationRetrievePrevNextForRelease() {
	ctx := s.Context()
	t := s.T()

	release := suite.NewRelease()
	require.NoError(t, s.Store.CreateRelease(ctx, release))
	require.False(t, release.ID.IsZero())

	first := suite.NewGeneration()
	first.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
	first.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, first))

	prev, next, err := s.Store.RetrievePrevNextGenerations(ctx, first)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.Nil(t, next)

	second := suite.NewGeneration()
	second.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
	second.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, second))

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, first)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(second.ID))
	require.Nil(t, next)

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, second)
	require.NoError(t, err)
	require.Nil(t, prev)
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(first.ID))

	third := suite.NewGeneration()
	third.ReleaseID = ulid.NullULID{ULID: release.ID, Valid: true}
	third.ExperimentID = ulid.NullULID{}
	require.NoError(t, s.Store.CreateGeneration(ctx, third))

	prev, next, err = s.Store.RetrievePrevNextGenerations(ctx, second)
	require.NoError(t, err)
	require.NotNil(t, prev)
	require.True(t, prev.ID.Equals(third.ID))
	require.NotNil(t, next)
	require.True(t, next.ID.Equals(first.ID))
}

// Test that golden examples are retrieved for a generation.
func (s *storeSuite) TestGenerationRetrieveGoldenExample() {
	ctx := s.Context()
	t := s.T()

	testCase := suite.NewTestCase()
	require.NoError(t, s.Store.CreateTestCase(ctx, testCase))
	require.False(t, testCase.ID.IsZero())

	generation := suite.NewGeneration()
	generation.Examples = append(generation.Examples, testCase)
	require.NoError(t, s.Store.CreateGeneration(ctx, generation))
	require.False(t, generation.ID.IsZero())

	// Update the golden example for the test case.
	testCase.GoldenExample = ulid.NullULID{ULID: generation.ID, Valid: true}
	require.NoError(t, s.Store.UpdateTestCase(ctx, testCase))

	generation, err := s.Store.RetrieveGeneration(ctx, generation.ID)
	require.NoError(t, err)
	require.NotNil(t, generation)
	require.Len(t, generation.Examples, 1)
	require.True(t, generation.Examples[0].ID.Equals(testCase.ID))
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
