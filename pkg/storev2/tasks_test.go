package store_test

import (
	"path/filepath"
	"runtime"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Task
//=============================================================================

// TestTaskCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestTaskCRUDRoundTrip() {
	ctx := s.Context()

	task := suite.NewTask()
	require.NoError(s.T(), s.Store.CreateTask(ctx, task))
	require.False(s.T(), task.ID.IsZero())
	require.NotEmpty(s.T(), task.Slug)

	rows, err := s.Store.ListTasks(ctx, (&filter.Filter{}).Where("id", filter.Eq, task.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), task.ID, rows[0].ID)
	require.Equal(s.T(), task.Name, rows[0].Name)
	require.Equal(s.T(), task.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveTask(ctx, task.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), task.Name, retrieved.Name)
	require.Equal(s.T(), task.Slug, retrieved.Slug)

	suite.UpdateTask(retrieved)
	require.NoError(s.T(), s.Store.UpdateTask(ctx, retrieved))

	updated, err := s.Store.RetrieveTask(ctx, task.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Name, updated.Name)
	require.Equal(s.T(), retrieved.Slug, updated.Slug)
	require.Equal(s.T(), enum.TaskStateExperimenting, updated.Status)

	require.NoError(s.T(), s.Store.DeleteTask(ctx, task.ID))

	_, err = s.Store.RetrieveTask(ctx, task.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestTaskIDMethods verifies Exists, Retrieve, and Delete accept id or slug
// identifiers and return errors for invalid types.
func (s *storeSuite) TestTaskIDMethods() {
	ctx := s.Context()
	t := s.T()
	bad := 42

	s.Run("exists by id", func() {
		id, err := s.Store.TaskExists(ctx, suite.TaskID)
		require.NoError(t, err)
		require.Equal(t, suite.TaskID, id)
	})

	s.Run("exists by slug", func() {
		id, err := s.Store.TaskExists(ctx, "fixture-task")
		require.NoError(t, err)
		require.Equal(t, suite.TaskID, id)
	})

	s.Run("retrieve by id", func() {
		task, err := s.Store.RetrieveTask(ctx, suite.TaskID)
		require.NoError(t, err)
		require.Equal(t, suite.TaskID, task.ID)
	})

	s.Run("retrieve by slug", func() {
		task, err := s.Store.RetrieveTask(ctx, "fixture-task")
		require.NoError(t, err)
		require.Equal(t, suite.TaskID, task.ID)
	})

	s.Run("exists not found", func() {
		_, err := s.Store.TaskExists(ctx, "no-such-task-slug")
		require.ErrorIs(t, err, tidal.ErrNotFound)
	})

	s.Run("invalid identifier exists", func() {
		_, err := s.Store.TaskExists(ctx, bad)
		require.ErrorIs(t, err, eerrors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier retrieve", func() {
		_, err := s.Store.RetrieveTask(ctx, bad)
		require.ErrorIs(t, err, eerrors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier delete", func() {
		require.ErrorIs(t, s.Store.DeleteTask(ctx, bad), eerrors.ErrInvalidIdentifier)
	})
}

// TestTaskSlugUniqueness verifies slug assignment and global uniqueness.
func (s *storeSuite) TestTaskSlugUniqueness() {
	ctx := s.Context()
	t := s.T()

	s.Run("assigns unique slug when base is taken", func() {
		task := suite.NewTask()
		task.Name = "Fixture Task"
		task.Slug = ""
		require.NoError(t, s.Store.CreateTask(ctx, task))
		require.NotEqual(t, "fixture-task", task.Slug)
		require.Regexp(t, "^fixture-task-[a-zA-Z]{4}$", task.Slug)
	})

	s.Run("rejects duplicate slug", func() {
		dup := suite.NewTask()
		dup.Slug = "fixture-task"
		require.ErrorIs(t, s.Store.CreateTask(ctx, dup), terrors.ErrAlreadyExists)
	})
}

// TestTaskMissingAgent verifies create rejects a missing agent reference.
func (s *storeSuite) TestTaskMissingAgent() {
	task := suite.NewTask()
	task.AgentID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateTask(s.Context(), task), terrors.ErrMissingReference)
}

// TestTaskUpdatePreservesAgentID verifies update does not mutate agent_id.
func (s *storeSuite) TestTaskUpdatePreservesAgentID() {
	ctx := s.Context()

	task := suite.NewTask()
	require.NoError(s.T(), s.Store.CreateTask(ctx, task))

	retrieved, err := s.Store.RetrieveTask(ctx, task.ID)
	require.NoError(s.T(), err)

	retrieved.AgentID = ulid.MakeSecure()
	suite.UpdateTask(retrieved)
	require.NoError(s.T(), s.Store.UpdateTask(ctx, retrieved))

	updated, err := s.Store.RetrieveTask(ctx, task.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.AgentID, updated.AgentID)
}

// TestTaskDeleteRestricted verifies a task referenced by experiments cannot be deleted.
func (s *storeSuite) TestTaskDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteTask(s.Context(), suite.TaskID), terrors.ErrDeleteRestricted)
}

// TestVerifyAndUpdate verifies VerifyAndUpdateTaskState only transitions draft and experimenting.
func (s *storeSuite) TestVerifyAndUpdate() {
	ctx := s.Context()
	t := s.T()

	// Fixture IDs — must match suite/testdata/*/verify_task_state.sql.
	emptyTaskID, _ := ulid.UUID("00000000-0000-4000-8000-000000000028")
	completeDraftTaskID, _ := ulid.UUID("00000000-0000-4000-8000-000000000029")
	experimentingTaskID, _ := ulid.UUID("00000000-0000-4000-8000-00000000002a")
	deployedTaskID, _ := ulid.UUID("00000000-0000-4000-8000-00000000002b")

	// Load fixture rows.
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	fixturePath := filepath.Join(filepath.Dir(file), "suite", "testdata", s.DSN().Provider, "verify_task_state.sql")
	require.NoError(t, fixtures.Fixture(fixturePath).Apply(ctx, s.DB, "test"))

	cases := []struct {
		name   string
		taskID ulid.ULID
		want   enum.TaskState
	}{
		{
			name:   "draft stays draft with no related rows",
			taskID: emptyTaskID,
			want:   enum.TaskStateDraft,
		},
		{
			name:   "draft stays draft when task_test_cases link is missing",
			taskID: suite.TaskID,
			want:   enum.TaskStateDraft,
		},
		{
			name:   "draft promotes when experiment, test case, and metric are present",
			taskID: completeDraftTaskID,
			want:   enum.TaskStateExperimenting,
		},
		{
			name:   "experimenting demotes when an experiment has no metrics",
			taskID: experimentingTaskID,
			want:   enum.TaskStateDraft,
		},
		{
			name:   "deployed is unchanged even when all counts are present",
			taskID: deployedTaskID,
			want:   enum.TaskStateDeployed,
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			require.NoError(t, s.Store.WithTx(ctx, nil, func(tx *store.Txn) error {
				return tx.VerifyAndUpdateTaskState(tc.taskID)
			}))

			task, err := s.Store.RetrieveTask(ctx, tc.taskID)
			require.NoError(t, err)
			require.Equal(t, tc.want, task.Status)
		})
	}
}
