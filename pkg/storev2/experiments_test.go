package store_test

import (
	"path/filepath"
	"runtime"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Experiment
//=============================================================================

// TestExperimentCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestExperimentCRUDRoundTrip() {
	ctx := s.Context()

	experiment := suite.NewExperiment()
	require.NoError(s.T(), s.Store.CreateExperiment(ctx, experiment))
	require.False(s.T(), experiment.ID.IsZero())
	require.NotEmpty(s.T(), experiment.Slug)

	rows, err := s.Store.ListExperiments(ctx, (&filter.Filter{}).Where("id", filter.Eq, experiment.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), experiment.ID, rows[0].ID)
	require.Equal(s.T(), experiment.Name, rows[0].Name)
	require.Equal(s.T(), experiment.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), experiment.Name, retrieved.Name)

	suite.UpdateExperiment(retrieved)
	require.NoError(s.T(), s.Store.UpdateExperiment(ctx, retrieved))

	updated, err := s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Name, updated.Name)
	require.Equal(s.T(), enum.ExperimentStatusReady, updated.Status)

	require.NoError(s.T(), s.Store.DeleteExperiment(ctx, experiment.ID))

	_, err = s.Store.RetrieveExperiment(ctx, experiment.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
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
		require.ErrorIs(t, err, eerrors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier retrieve", func() {
		_, err := s.Store.RetrieveExperiment(ctx, bad)
		require.ErrorIs(t, err, eerrors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier delete", func() {
		require.ErrorIs(t, s.Store.DeleteExperiment(ctx, bad), eerrors.ErrInvalidIdentifier)
	})
}

// TestExperimentSlugUniqueness verifies slug assignment and global uniqueness.
func (s *storeSuite) TestExperimentSlugUniqueness() {
	ctx := s.Context()
	t := s.T()

	s.Run("assigns unique slug when base is taken", func() {
		experiment := suite.NewExperiment()
		experiment.Name = "Fixture Experiment"
		experiment.Slug = ""
		require.NoError(t, s.Store.CreateExperiment(ctx, experiment))
		require.NotEqual(t, "fixture-experiment", experiment.Slug)
		require.Regexp(t, "^fixture-experiment-[a-zA-Z]{4}$", experiment.Slug)
	})

	s.Run("rejects duplicate slug", func() {
		dup := suite.NewExperiment()
		dup.Slug = "fixture-experiment"
		require.ErrorIs(t, s.Store.CreateExperiment(ctx, dup), terrors.ErrAlreadyExists)
	})
}

// TestExperimentMissingTask verifies create rejects a missing task reference.
func (s *storeSuite) TestExperimentMissingTask() {
	experiment := suite.NewExperiment()
	experiment.TaskID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateExperiment(s.Context(), experiment), terrors.ErrMissingReference)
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

	// Must match suite/testdata/*/create_updates_task_state.sql.
	taskID, err := ulid.UUID("00000000-0000-4000-8000-000000000024")
	require.NoError(t, err)

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	fixturePath := filepath.Join(filepath.Dir(file), "suite", "testdata", s.DSN().Provider, "create_updates_task_state.sql")
	require.NoError(t, fixtures.Fixture(fixturePath).Apply(ctx, s.DB, "test"))

	experiment := suite.NewExperiment()
	experiment.TaskID = taskID
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))

	retrieved, err := s.Store.RetrieveTask(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, enum.TaskStateExperimenting, retrieved.Status)
}

// TestExperimentDeleteRestricted verifies an experiment referenced by a generation cannot be deleted.
func (s *storeSuite) TestExperimentDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteExperiment(s.Context(), suite.ExperimentID), terrors.ErrDeleteRestricted)
}
