package store_test

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

func (s *storeSuite) TestExperimentExporter() {
	ctx := s.Context()
	require := s.Require()

	// Create some experiments for export.
	experiments := []*models.Experiment{
		suite.NewExperiment(),
		suite.NewExperiment(),
	}
	experiments[0].Status = enum.ExperimentStatusCompleted
	experiments[1].Status = enum.ExperimentStatusReview
	for _, experiment := range experiments {
		require.NoError(s.Store.CreateExperiment(ctx, experiment))
	}

	// Add IDs to the exporter.
	exporter := &store.ExperimentExporter{}
	require.NoError(exporter.AddExperimentIDs(ctx, s.Store, []ulid.ULID{experiments[0].ID, experiments[1].ID}))

	// Verify both experiments can be exported.
	tasks := make([]*task.Task, 0, 2)
	for task := range exporter.Tasks() {
		require.NotNil(task)
		tasks = append(tasks, task)
	}
	require.Len(tasks, 2)
	require.Equal(experiments[0].ID, tasks[0].ID)
	require.Equal(experiments[1].ID, tasks[1].ID)
}

func (s *storeSuite) TestReleaseExporter() {
	ctx := s.Context()
	require := s.Require()

	// Create some releases for export.
	releases := []*models.Release{
		suite.NewRelease(),
		suite.NewRelease(),
	}
	for _, release := range releases {
		require.NoError(s.Store.CreateRelease(ctx, release))
	}

	// Add IDs to the exporter.
	exporter := &store.ReleaseExporter{}
	require.NoError(exporter.AddReleaseIDs(ctx, s.Store, []ulid.ULID{releases[0].ID, releases[1].ID}))

	// Verify both releases can be exported.
	tasks := make([]*task.Task, 0, 2)
	for task := range exporter.Tasks() {
		require.NotNil(task)
		tasks = append(tasks, task)
	}
	require.Len(tasks, 2)
	require.Equal(releases[0].ID, tasks[0].ID)
	require.Equal(releases[0].Version, tasks[0].Version)
	require.Equal(releases[1].ID, tasks[1].ID)
	require.Equal(releases[1].Version, tasks[1].Version)
}
