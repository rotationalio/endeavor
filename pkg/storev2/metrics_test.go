package store_test

import (
	"path/filepath"
	"runtime"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Metric
//=============================================================================

// TestMetricCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestMetricCRUDRoundTrip() {
	ctx := s.Context()

	metric := suite.NewMetric()
	require.NoError(s.T(), s.Store.CreateMetric(ctx, metric))
	require.False(s.T(), metric.ID.IsZero())
	require.NotEmpty(s.T(), metric.Slug)

	rows, err := s.Store.ListMetrics(ctx, (&filter.Filter{}).Where("id", filter.Eq, metric.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMetric(metric, rows[0]))

	retrieved, err := s.Store.RetrieveMetric(ctx, metric.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMetric(metric, retrieved))

	suite.UpdateMetric(retrieved)
	require.NoError(s.T(), s.Store.UpdateMetric(ctx, retrieved))

	updated, err := s.Store.RetrieveMetric(ctx, metric.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMetric(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteMetric(ctx, metric.ID))

	_, err = s.Store.RetrieveMetric(ctx, metric.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestMetricDuplicateSlug verifies task-local slug uniqueness is enforced.
func (s *storeSuite) TestMetricDuplicateSlug() {
	ctx := s.Context()

	dup := suite.NewMetric()
	dup.Slug = "fixture-metric"
	require.ErrorIs(s.T(), s.Store.CreateMetric(ctx, dup), terrors.ErrAlreadyExists)
}

// TestMetricMissingTask verifies create rejects a missing task reference.
func (s *storeSuite) TestMetricMissingTask() {
	metric := suite.NewMetric()
	metric.TaskID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateMetric(s.Context(), metric), terrors.ErrMissingReference)
}

// TestMetricListByTask verifies list filters by task_id.
func (s *storeSuite) TestMetricListByTask() {
	ctx := s.Context()

	metric := suite.NewMetric()
	require.NoError(s.T(), s.Store.CreateMetric(ctx, metric))

	otherTask := suite.NewTask()
	require.NoError(s.T(), s.Store.CreateTask(ctx, otherTask))

	otherMetric := suite.NewMetric()
	otherMetric.TaskID = otherTask.ID
	require.NoError(s.T(), s.Store.CreateMetric(ctx, otherMetric))

	rows, err := s.Store.ListMetrics(ctx, (&filter.Filter{}).
		Where("task_id", filter.Eq, suite.TaskID))
	require.NoError(s.T(), err)
	require.NotEmpty(s.T(), rows)

	var found bool
	for _, row := range rows {
		require.Equal(s.T(), suite.TaskID, row.TaskID)
		if row.ID == metric.ID {
			found = true
			require.True(s.T(), suite.EqualMetric(metric, row))
		}
		require.NotEqual(s.T(), otherMetric.ID, row.ID)
	}
	require.True(s.T(), found, "created metric not in filtered list")
}

// TestMetricUpdatePreservesTaskID verifies update does not mutate task_id.
func (s *storeSuite) TestMetricUpdatePreservesTaskID() {
	ctx := s.Context()

	metric := suite.NewMetric()
	require.NoError(s.T(), s.Store.CreateMetric(ctx, metric))

	retrieved, err := s.Store.RetrieveMetric(ctx, metric.ID)
	require.NoError(s.T(), err)

	retrieved.TaskID = ulid.MakeSecure()
	suite.UpdateMetric(retrieved)
	require.NoError(s.T(), s.Store.UpdateMetric(ctx, retrieved))

	updated, err := s.Store.RetrieveMetric(ctx, metric.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.TaskID, updated.TaskID)
}

// TestMetricRetrieveByTaskSlug verifies task-scoped slug lookup returns the expected metric.
// TODO: implement when RetrieveMetricByTaskSlug stub is filled in.
func (s *storeSuite) TestMetricRetrieveByTaskSlug() {
	s.T().Skip("TODO: implement RetrieveMetricByTaskSlug")
}

// TestMetricCreateUpdatesTaskState verifies create triggers VerifyAndUpdateTaskState for the owning task.
func (s *storeSuite) TestMetricCreateUpdatesTaskState() {
	ctx := s.Context()
	t := s.T()

	// Must match suite/testdata/*/create_updates_task_state.sql.
	taskID, err := ulid.UUID("00000000-0000-4000-8000-000000000019")
	require.NoError(t, err)

	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	fixturePath := filepath.Join(filepath.Dir(file), "suite", "testdata", s.DSN().Provider, "create_updates_task_state.sql")
	require.NoError(t, fixtures.Fixture(fixturePath).Apply(ctx, s.DB, "test"))

	metric := suite.NewMetric()
	metric.TaskID = taskID
	require.NoError(t, s.Store.CreateMetric(ctx, metric))

	task, err := s.Store.RetrieveTask(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, enum.TaskStateExperimenting, task.Status)
}
