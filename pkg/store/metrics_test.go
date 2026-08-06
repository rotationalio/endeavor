package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/mock"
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

type metricSlugFixture struct {
	taskSlug   string
	metricSlug string
}

// TestMetricSlugUniqueness verifies metric slug generation and collision handling
// against the real store database.
func (s *storeSuite) TestMetricSlugUniqueness() {
	ctx := s.Context()
	require := s.Require()

	tests := []struct {
		name       string
		taskSlug   string
		metricName string
		inputSlug  string
		fixtures   []metricSlugFixture
		wantSlug   string
		wantRegexp string
		wantErr    error
	}{
		{
			name:       "available explicit slug",
			taskSlug:   "metric-available-task",
			metricName: "Quality",
			inputSlug:  "quality",
			wantSlug:   "quality",
		},
		{
			name:       "available name-derived slug",
			taskSlug:   "metric-derived-task",
			metricName: "Generated Quality",
			wantSlug:   "generated-quality",
		},
		{
			name:       "reserved slug prefixes task slug",
			taskSlug:   "metric-reserved-task",
			metricName: "Default Quality",
			inputSlug:  "default",
			wantSlug:   "metric-reserved-task-default",
		},
		{
			name:       "global collision prefixes task slug",
			taskSlug:   "metric-global-task",
			metricName: "Quality",
			inputSlug:  "quality-global",
			fixtures: []metricSlugFixture{
				{taskSlug: "metric-global-existing", metricSlug: "quality-global"},
			},
			wantSlug: "metric-global-task-quality-global",
		},
		{
			name:       "name-derived collision prefixes task slug",
			taskSlug:   "metric-derived-collision-task",
			metricName: "Generated Collision",
			fixtures: []metricSlugFixture{
				{taskSlug: "metric-derived-existing", metricSlug: "generated-collision"},
			},
			wantSlug: "metric-derived-collision-task-generated-collision",
		},
		{
			name:       "prefixed collision retries with suffix",
			taskSlug:   "metric-prefix-task",
			metricName: "Quality",
			inputSlug:  "quality-prefix",
			fixtures: []metricSlugFixture{
				{taskSlug: "metric-prefix-original", metricSlug: "quality-prefix"},
				{taskSlug: "metric-prefix-existing", metricSlug: "metric-prefix-task-quality-prefix"},
			},
			wantRegexp: `^metric-prefix-task-quality-prefix-[a-z]{4}$`,
		},
		{
			name:     "empty slug returns an error",
			taskSlug: "metric-empty-task",
			wantErr:  errors.ErrEmptySlug,
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			for _, fixture := range tc.fixtures {
				task := suite.NewTask()
				task.Name = fixture.taskSlug
				task.Slug = fixture.taskSlug
				require.NoError(s.Store.CreateTask(ctx, task))

				metric := suite.NewMetric()
				metric.TaskID = task.ID
				metric.Slug = fixture.metricSlug
				require.NoError(s.Store.CreateMetric(ctx, metric))
			}

			task := suite.NewTask()
			task.Name = tc.taskSlug
			task.Slug = tc.taskSlug
			require.NoError(s.Store.CreateTask(ctx, task))

			metric := suite.NewMetric()
			metric.TaskID = task.ID
			metric.Name = tc.metricName
			metric.Slug = tc.inputSlug

			err := s.Store.CreateMetric(ctx, metric)
			if tc.wantErr != nil {
				require.ErrorIs(err, tc.wantErr)
				return
			}

			require.NoError(err)
			if tc.wantSlug != "" {
				require.Equal(tc.wantSlug, metric.Slug)
			}
			if tc.wantRegexp != "" {
				require.Regexp(tc.wantRegexp, metric.Slug)
			}
		})
	}
}

// TestMetricSlugUniquenessMock exhaustively exercises metric slug collision
// handling with mocked database rows.
func TestMetricSlugUniquenessMock(t *testing.T) {
	tests := []struct {
		name        string
		metricName  string
		inputSlug   string
		rows        []mockRowSpec
		wantSlug    string
		wantRegexp  string
		wantErr     error
		wantAnyErr  bool
		wantQueries int
	}{
		{
			name:        "available explicit slug",
			metricName:  "Quality",
			inputSlug:   "quality",
			rows:        metricStateRows(false),
			wantSlug:    "quality",
			wantQueries: 2,
		},
		{
			name:        "available name-derived slug",
			metricName:  "Generated Quality",
			rows:        metricStateRows(false),
			wantSlug:    "generated-quality",
			wantQueries: 2,
		},
		{
			name:       "global collision prefixes task slug",
			metricName: "Quality",
			inputSlug:  "quality",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{"task-slug"}},
				{values: []any{false}},
				{values: []any{int64(0), int64(0), int64(1), "draft"}},
			},
			wantSlug:    "task-slug-quality",
			wantQueries: 4,
		},
		{
			name:       "reserved slug prefixes task slug",
			metricName: "Default Quality",
			inputSlug:  "default",
			rows: []mockRowSpec{
				{values: []any{"task-slug"}},
				{values: []any{false}},
				{values: []any{int64(0), int64(0), int64(1), "draft"}},
			},
			wantSlug:    "task-slug-default",
			wantQueries: 3,
		},
		{
			name:       "name-derived collision prefixes task slug",
			metricName: "Generated Quality",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{"task-slug"}},
				{values: []any{false}},
				{values: []any{int64(0), int64(0), int64(1), "draft"}},
			},
			wantSlug:    "task-slug-generated-quality",
			wantQueries: 4,
		},
		{
			name:       "prefixed collision retries with suffix",
			metricName: "Quality",
			inputSlug:  "quality",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{"task-slug"}},
				{values: []any{true}},
				{values: []any{false}},
				{values: []any{int64(0), int64(0), int64(1), "draft"}},
			},
			wantRegexp:  `^task-slug-quality-[a-z]{4}$`,
			wantQueries: 5,
		},
		{
			name:       "returns constraint error after prefix collisions",
			metricName: "Quality",
			inputSlug:  "quality",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{"task-slug"}},
				{values: []any{true}},
				{values: []any{true}},
				{values: []any{true}},
			},
			wantErr:     errors.ErrSlugConstraint,
			wantQueries: 5,
		},
		{
			name:        "returns initial uniqueness query error",
			metricName:  "Quality",
			inputSlug:   "quality",
			rows:        []mockRowSpec{{error: true}},
			wantAnyErr:  true,
			wantQueries: 1,
		},
		{
			name:       "returns task slug query error",
			metricName: "Quality",
			inputSlug:  "quality",
			rows: []mockRowSpec{
				{values: []any{true}},
				{error: true},
			},
			wantAnyErr:  true,
			wantQueries: 2,
		},
		{
			name:       "returns prefixed uniqueness query error",
			metricName: "Quality",
			inputSlug:  "quality",
			rows: []mockRowSpec{
				{values: []any{true}},
				{values: []any{"task-slug"}},
				{error: true},
			},
			wantAnyErr:  true,
			wantQueries: 3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx, backend, cleanup := newSlugTxn(t, tc.rows)
			t.Cleanup(cleanup)

			metric := suite.NewMetric()
			metric.TaskID = ulid.MakeSecure()
			metric.Name = tc.metricName
			metric.Slug = tc.inputSlug

			_, err := tx.CreateMetric(metric)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else if tc.wantAnyErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				if tc.wantSlug != "" {
					require.Equal(t, tc.wantSlug, metric.Slug)
				}
				if tc.wantRegexp != "" {
					require.Regexp(t, tc.wantRegexp, metric.Slug)
				}
			}

			backend.AssertCalls(t, mock.QueryRow, tc.wantQueries)
			if err != nil {
				backend.AssertNotCalled(t, mock.Exec)
			} else {
				backend.AssertCalls(t, mock.Exec, 1)
			}
		})
	}
}

func metricStateRows(available bool) []mockRowSpec {
	return []mockRowSpec{
		{values: []any{available}},
		{values: []any{int64(0), int64(0), int64(1), "draft"}},
	}
}
