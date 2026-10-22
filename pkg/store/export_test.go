package store_test

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Exports experiment tasks with their execution metadata intact.
func (s *storeSuite) TestExperimentExporter() {
	ctx := s.Context()
	require := s.Require()

	// Create experiments eligible for export.
	experiments := []*models.Experiment{
		suite.NewExperiment(),
		suite.NewExperiment(),
	}
	experiments[0].Status = enum.ExperimentStatusCompleted
	experiments[1].Status = enum.ExperimentStatusReview
	for _, experiment := range experiments {
		require.NoError(s.Store.CreateExperiment(ctx, experiment))
	}

	// Export both selected experiments to a Horizon archive.
	exporter := &store.ExperimentExporter{}
	require.NoError(exporter.AddExperimentIDs(ctx, s.Store, []ulid.ULID{experiments[0].ID, experiments[1].ID}))
	listed := make(map[ulid.ULID]*task.Task, 2)
	for exported := range exporter.Tasks() {
		listed[exported.ID] = exported
	}
	require.Len(listed, 2)

	// A single selected task round-trips with its experiment policy.
	roundTripExporter := &store.ExperimentExporter{}
	require.NoError(roundTripExporter.AddExperimentIDs(ctx, s.Store, []ulid.ULID{experiments[0].ID}))
	tasks := roundTripTasks(s.T(), roundTripExporter)
	require.Len(tasks, 1)
	require.Equal(experiments[0].ID, tasks[0].ID)
	require.Equal(string(execution.Experiment), tasks[0].Metadata[execution.MetadataKey])
}

// Exports release snapshots with their frozen configuration and release metadata.
func (s *storeSuite) TestReleaseExporter() {
	ctx := s.Context()
	require := s.Require()

	// Store a frozen task snapshot and another ordinary release.
	frozenTask := &task.Task{
		Slug:        "frozen-task",
		Name:        "Snapshot Name",
		Description: "Snapshot description",
		Model:       task.Model{Slug: "provider/snapshot-model"},
		Input:       &schema.Input{},
		Output:      &schema.Output{},
		Prompts: templates.Templates{
			&templates.Template{Role: prompts.RoleUser, Content: "Use the frozen prompt."},
		},
		Metadata: metadata.Metadata{"source": "snapshot"},
	}
	data, err := json.Marshal(frozenTask)
	require.NoError(err)

	releases := []*models.Release{
		suite.NewRelease(),
		suite.NewRelease(),
	}
	taskRecord, err := s.Store.RetrieveTask(ctx, releases[1].TaskID)
	require.NoError(err)
	taskRecord.Description = sql.NullString{String: "Fixture task description", Valid: true}
	require.NoError(s.Store.UpdateTask(ctx, taskRecord))

	releases[0].Horizon = fields.JSONB(data)
	for _, release := range releases {
		require.NoError(s.Store.CreateRelease(ctx, release))
	}

	// Export both releases and read the generated archive back.
	exporter := &store.ReleaseExporter{}
	require.NoError(exporter.AddReleaseIDs(ctx, s.Store, []ulid.ULID{releases[0].ID, releases[1].ID}))
	listed := make(map[ulid.ULID]*task.Task, 2)
	for exported := range exporter.Tasks() {
		listed[exported.ID] = exported
	}
	require.Len(listed, 2)
	require.Equal(releases[0].Version, listed[releases[0].ID].Version)
	require.Equal(releases[1].Version, listed[releases[1].ID].Version)
	require.Equal("fixture-task", listed[releases[1].ID].Slug)
	require.Equal("Fixture Task", listed[releases[1].ID].Name)
	require.Equal("Fixture task description", listed[releases[1].ID].Description)

	// The frozen task configuration is retained through an archive round trip.
	roundTripExporter := &store.ReleaseExporter{}
	require.NoError(roundTripExporter.AddReleaseIDs(ctx, s.Store, []ulid.ULID{releases[0].ID}))
	tasks := roundTripTasks(s.T(), roundTripExporter)
	require.Len(tasks, 1)
	require.Equal(releases[0].ID, tasks[0].ID)
	require.Equal(releases[0].Version, tasks[0].Version)
	require.Equal("frozen-task", tasks[0].Slug)
	require.Equal("Snapshot Name", tasks[0].Name)
	require.Equal("Snapshot description", tasks[0].Description)
	require.Equal("provider/snapshot-model", tasks[0].Model.Slug)
	require.Equal("Use the frozen prompt.", tasks[0].Prompts[0].Content)
	require.Equal("snapshot", tasks[0].Metadata["source"])
	require.Equal(string(execution.Release), tasks[0].Metadata[execution.MetadataKey])

}

// roundTripTasks writes an exporter to a ZIP archive and reads its tasks back.
func roundTripTasks(t *testing.T, exporter task.Exporter) []*task.Task {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tasks.zip")
	writer, err := archive.Open(path, archive.ModeWrite)
	require.NoError(t, err)
	require.NoError(t, task.Transfer(exporter, writer))
	require.NoError(t, writer.Close())

	reader, err := archive.Open(path, archive.ModeRead)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })

	var tasks []*task.Task
	for exported := range reader.Tasks() {
		tasks = append(tasks, exported)
	}
	require.NoError(t, reader.Err())
	return tasks
}
