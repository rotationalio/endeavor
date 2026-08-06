package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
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

	rows, err := s.Store.ListMetrics(ctx, filter.Where("id", filter.Eq, metric.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), metric.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveMetric(ctx, metric.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), metric.Equal(retrieved))

	suite.UpdateMetric(retrieved)
	require.NoError(s.T(), s.Store.UpdateMetric(ctx, retrieved))

	updated, err := s.Store.RetrieveMetric(ctx, metric.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteMetric(ctx, metric.ID))

	_, err = s.Store.RetrieveMetric(ctx, metric.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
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
	t := s.T()

	s.applyTestFixture("list_metrics_by_task.sql")

	rows, err := s.Store.ListMetrics(ctx, filter.Where("task_id", filter.Eq, suite.TaskID))
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	var found bool
	for _, row := range rows {
		require.Equal(t, suite.TaskID, row.TaskID)
		if row.ID == testdata.ListFilterMetricID {
			found = true
			require.Equal(t, "list-filter-metric", row.Slug)
		}
		require.NotEqual(t, testdata.ListFilterOtherMetricID, row.ID)
	}
	require.True(t, found, "list-filter metric not in filtered list")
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

	s.applyTestFixture("create_updates_task_state.sql")

	metric := suite.NewMetric()
	metric.TaskID = testdata.TaskMetricCreateHookID
	require.NoError(t, s.Store.CreateMetric(ctx, metric))

	task, err := s.Store.RetrieveTask(ctx, testdata.TaskMetricCreateHookID)
	require.NoError(t, err)
	require.Equal(t, enum.TaskStateExperimenting, task.Status)
}

func (s *storeSuite) TestMetricSlugUniqueness() {
	ctx := s.Context()
	require := s.Require()

	// Create a task with a completeness metric.
	task1 := suite.NewTask()
	task1.Name = "Summarize Article"
	task1.Slug = "summarize-article"
	require.NoError(s.Store.CreateTask(ctx, task1))

	metric1 := suite.NewMetric()
	metric1.TaskID = task1.ID
	metric1.Name = "Completeness"
	metric1.Slug = "completeness"

	// Create a second task with a different name but the same completeness metric.
	task2 := suite.NewTask()
	task2.Name = "Summarize Safety Protocol"
	task2.Slug = "summarize-safety-protocol"
	require.NoError(s.Store.CreateTask(ctx, task2))

	require.NoError(s.Store.CreateMetric(ctx, metric1))
	require.Equal("completeness", metric1.Slug)

	metric2 := suite.NewMetric()
	metric2.TaskID = task2.ID
	metric2.Name = "Completeness"
	metric2.Slug = "completeness"
	require.NoError(s.Store.CreateMetric(ctx, metric2))
	require.Equal("summarize-safety-protocol-completeness", metric2.Slug)

	// Create a third task with the same name and the same completeness metric.
	task3 := suite.NewTask()
	task3.Name = "Summarize Article"
	task3.Slug = "summarize-article"
	require.NoError(s.Store.CreateTask(ctx, task3))
	require.Regexp("^summarize-article-[a-zA-Z]{4}$", task3.Slug)

	metric3 := suite.NewMetric()
	metric3.TaskID = task3.ID
	metric3.Name = "Completeness"
	metric3.Slug = "completeness"
	require.NoError(s.Store.CreateMetric(ctx, metric3))
	require.Equal(task3.Slug+"-completeness", metric3.Slug)
}
