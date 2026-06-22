package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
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

	rows, err := s.Store.ListMetrics(ctx, (&filter.Filter{}).
		Where("task_id", filter.Eq, suite.TaskID).
		Where("id", filter.Eq, metric.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMetric(metric, rows[0]))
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
// TODO: implement when Task store helpers exist for VerifyAndUpdateTaskState.
func (s *storeSuite) TestMetricCreateUpdatesTaskState() {
	s.T().Skip("TODO: needs Task store VerifyAndUpdateTaskState helper after metric create")
}
