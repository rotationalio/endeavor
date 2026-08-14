package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Experiment
//=============================================================================

// TestExperimentCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestExperimentCRUDRoundTrip() {
	ctx := s.Context()
	require := s.Require()

	experiment := suite.NewExperiment()
	require.NoError(s.Store.CreateExperiment(ctx, experiment))
	require.False(experiment.ID.IsZero())
	require.NotEmpty(experiment.Slug)

	rows, err := s.Store.ListExperiments(ctx, filter.Where("id", filter.Eq, experiment.ID))
	require.NoError(err)
	require.Len(rows, 1)
	require.Equal(experiment.ID, rows[0].ID)
	require.Equal(experiment.Name, rows[0].Name)
	require.Equal(experiment.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(err)
	require.Equal(experiment.Name, retrieved.Name)

	suite.UpdateExperiment(retrieved)
	require.NoError(s.Store.UpdateExperiment(ctx, retrieved))

	updated, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(err)
	require.Equal(retrieved.Name, updated.Name)
	require.Equal(enum.ExperimentStatusReady, updated.Status)

	require.NoError(s.Store.DeleteExperiment(ctx, experiment.ID))

	_, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.ErrorIs(err, tidal.ErrNotFound)
}

// TestExperimentIDMethods verifies Exists, Retrieve, and Delete accept id or slug
// identifiers and return errors for invalid types.
func (s *storeSuite) TestExperimentIDMethods() {
	ctx := s.Context()
	t := s.T()
	bad := 42

	s.Run("exists by id", func() {
		id, err := s.Store.ExperimentExists(ctx, suite.ExperimentID)
		require.NoError(t, err)
		require.Equal(t, suite.ExperimentID, id)
	})

	s.Run("exists by slug", func() {
		id, err := s.Store.ExperimentExists(ctx, "fixture-experiment")
		require.NoError(t, err)
		require.Equal(t, suite.ExperimentID, id)
	})

	s.Run("retrieve by id", func() {
		experiment, err := s.Store.RetrieveExperiment(ctx, suite.ExperimentID)
		require.NoError(t, err)
		require.Equal(t, suite.ExperimentID, experiment.ID)
	})

	s.Run("retrieve by slug", func() {
		experiment, err := s.Store.RetrieveExperiment(ctx, "fixture-experiment")
		require.NoError(t, err)
		require.Equal(t, suite.ExperimentID, experiment.ID)
	})

	s.Run("exists not found", func() {
		_, err := s.Store.ExperimentExists(ctx, "no-such-experiment-slug")
		require.ErrorIs(t, err, tidal.ErrNotFound)
	})

	s.Run("invalid identifier exists", func() {
		_, err := s.Store.ExperimentExists(ctx, bad)
		require.ErrorIs(t, err, errors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier retrieve", func() {
		_, err := s.Store.RetrieveExperiment(ctx, bad)
		require.ErrorIs(t, err, errors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier delete", func() {
		require.ErrorIs(t, s.Store.DeleteExperiment(ctx, bad), errors.ErrInvalidIdentifier)
	})
}

func (s *storeSuite) TestRetrieveExperimentTestCaseLoadsExecutionResources() {
	ctx := s.Context()
	require := s.Require()

	association := suite.NewExperimentTestCase()
	require.NoError(s.Store.CreateExperimentTestCase(ctx, association))

	retrieved, err := s.Store.RetrieveExperimentTestCase(ctx, association.ExperimentID, association.TestCaseVersionID)
	require.NoError(err)
	require.NotNil(retrieved.Experiment)
	require.NotNil(retrieved.Experiment.Model)
	require.Equal(suite.ModelID, retrieved.Experiment.Model.ID)
	require.NotNil(retrieved.TestCaseVersion)
	require.NotNil(retrieved.TestCase)
}

func (s *storeSuite) TestUpdateExperimentStatus() {
	ctx := s.Context()
	require := s.Require()

	experiment, err := s.Store.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(err)
	experiment.Status = enum.ExperimentStatusActive
	require.NoError(s.Store.UpdateExperiment(ctx, experiment))

	first := suite.NewExperimentTestCase()
	first.Status = status.Running
	require.NoError(s.Store.CreateExperimentTestCase(ctx, first))

	version := suite.NewTestCaseVersion()
	require.NoError(s.Store.CreateTestCaseVersion(ctx, version))
	second := &models.ExperimentTestCase{
		ExperimentID:      suite.ExperimentID,
		TestCaseVersionID: version.ID,
		Status:            status.Succeeded,
	}
	require.NoError(s.Store.CreateExperimentTestCase(ctx, second))

	require.NoError(s.Store.UpdateExperimentStatus(ctx, suite.ExperimentID))
	experiment, err = s.Store.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(err)
	require.Equal(enum.ExperimentStatusActive, experiment.Status)

	first.Status = status.Succeeded
	require.NoError(s.Store.UpdateExperimentTestCase(ctx, first))
	require.NoError(s.Store.UpdateExperimentStatus(ctx, suite.ExperimentID))
	experiment, err = s.Store.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(err)
	require.Equal(enum.ExperimentStatusReview, experiment.Status)

	experiment.Status = enum.ExperimentStatusActive
	require.NoError(s.Store.UpdateExperiment(ctx, experiment))
	first.Status = status.Failed
	require.NoError(s.Store.UpdateExperimentTestCase(ctx, first))
	require.NoError(s.Store.UpdateExperimentStatus(ctx, suite.ExperimentID))
	experiment, err = s.Store.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(err)
	require.Equal(enum.ExperimentStatusError, experiment.Status)
}

// TestExperimentSlugUniqueness verifies slug assignment and global uniqueness.
func (s *storeSuite) TestExperimentSlugUniqueness() {
	ctx := s.Context()
	require := s.Require()
	s.Run("assigns unique slug from name", func() {
		experiment := suite.NewExperiment()
		experiment.Name = "Fixture Experiment"
		experiment.Slug = ""
		require.NoError(s.Store.CreateExperiment(ctx, experiment))
		require.NotEqual("fixture-experiment", experiment.Slug)
		require.Regexp("^fixture-experiment-[a-zA-Z]{4}$", experiment.Slug)
	})

	s.Run("assigns unique slug when duplicated", func() {
		experiment := suite.NewExperiment()
		experiment.Name = "Different Experiment Name"
		experiment.Slug = "fixture-experiment"
		require.NoError(s.Store.CreateExperiment(ctx, experiment))
		require.NotEqual("fixture-experiment", experiment.Slug)
		require.Regexp("^fixture-experiment-[a-zA-Z]{4}$", experiment.Slug)
	})
}

// TestExperimentMissingTask verifies create rejects a missing task reference.
func (s *storeSuite) TestExperimentMissingTask() {
	experiment := suite.NewExperiment()
	experiment.TaskID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateExperiment(s.Context(), experiment), errors.TidalErrMissingReference)
}

// TestExperimentUpdatePreservesTaskID verifies update does not mutate task_id.
func (s *storeSuite) TestExperimentUpdatePreservesTaskID() {
	ctx := s.Context()

	experiment := suite.NewExperiment()
	require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))

	retrieved, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(s.T(), err)

	retrieved.TaskID = ulid.MakeSecure()
	suite.UpdateExperiment(retrieved)
	require.NoError(s.T(), s.Store.UpdateExperiment(ctx, retrieved))

	updated, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.TaskID, updated.TaskID)
}

// TestExperimentCreateUpdatesTaskState verifies create triggers VerifyAndUpdateTaskState for the owning task.
func (s *storeSuite) TestExperimentCreateUpdatesTaskState() {
	ctx := s.Context()
	t := s.T()

	s.applyTestFixture("create_updates_task_state.sql")

	experiment := suite.NewExperiment()
	experiment.TaskID = testdata.TaskExperimentCreateHookID
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))

	retrieved, err := s.Store.RetrieveTask(ctx, testdata.TaskExperimentCreateHookID)
	require.NoError(t, err)
	require.Equal(t, enum.TaskStateExperimenting, retrieved.Status)
}

// TestExperimentDeleteCascadesGenerations verifies deleting an experiment also
// deletes generations owned by that experiment.
func (s *storeSuite) TestExperimentDeleteCascadesGenerations() {
	require.NoError(s.T(), s.Store.DeleteExperiment(s.Context(), suite.ExperimentID))
	_, err := s.Store.RetrieveGeneration(s.Context(), suite.GenerationID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

func (s *storeSuite) TestCreateExperiments() {
	ctx := s.Context()
	t := s.T()

	experiments := []*models.Experiment{
		suite.NewExperiment(),
		suite.NewExperiment(),
	}

	require.NoError(t, s.Store.CreateExperiments(ctx, experiments))
	require.Len(t, experiments, 2)
	require.Equal(t, experiments[0].ID, experiments[0].ID)
	require.Equal(t, experiments[1].ID, experiments[1].ID)
}
