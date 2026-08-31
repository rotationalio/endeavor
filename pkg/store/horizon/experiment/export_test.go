package experiment

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/archive"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Rejects export requests that do not identify any Experiments.
func TestExportRequiresExperimentIDs(t *testing.T) {
	_, err := Export(context.Background(), nil, nil)
	require.ErrorIs(t, err, ErrExperimentIDsRequired)
}

// Deduplicates and sorts Experiment IDs while rejecting zero IDs.
func TestExportNormalizesExperimentIDs(t *testing.T) {
	first := ulid.Make()
	second := ulid.Make()

	normalized, err := normalizeIDs([]ulid.ULID{second, first, second})
	require.NoError(t, err)
	require.Equal(t, []ulid.ULID{first, second}, normalized)

	_, err = normalizeIDs([]ulid.ULID{ulid.Zero})
	require.ErrorIs(t, err, ErrExperimentIDZero)
}

// Rejects Experiments that are not in successful final states.
func TestExportRejectsNonExportableExperiment(t *testing.T) {
	for _, status := range []enum.ExperimentStatus{
		enum.ExperimentStatusUnknown,
		enum.ExperimentStatusDraft,
		enum.ExperimentStatusReady,
		enum.ExperimentStatusActive,
		enum.ExperimentStatusError,
		enum.ExperimentStatusArchived,
	} {
		t.Run(status.String(), func(t *testing.T) {
			experiment := newProjectionExperiment()
			experiment.Status = status
			st := openMockExperimentStore(t, experiment)

			_, err := Export(context.Background(), st, []ulid.ULID{experiment.ID})
			require.ErrorIs(t, err, ErrExperimentNotExportable)
		})
	}
}

// Projects selected Experiment data into Horizon Agent and Task documents.
func TestExporterProjectsExperiments(t *testing.T) {
	experiment := newProjectionExperiment()
	st := openMockExperimentStore(t, experiment)

	exporter, err := Export(context.Background(), st, []ulid.ULID{experiment.ID})
	require.NoError(t, err)
	require.Equal(t, []ulid.ULID{experiment.ID}, exporter.IDs)

	agents, tasks := collectExport(exporter)
	require.Len(t, agents, 1)
	require.Len(t, tasks, 1)
	require.Equal(t, experiment.Task.Agent.ID, agents[0].ID)
	require.Equal(t, experiment.ID, tasks[0].ID)
	require.Equal(t, experiment.Task.Name, tasks[0].Name)
	require.Equal(t, "model", tasks[0].Model.Slug)
	require.Equal(t, "input", tasks[0].Input.Name)
	require.Equal(t, "output", tasks[0].Output.Name)
	require.Len(t, tasks[0].Prompts, 1)
	require.Equal(t, []string{(*experiment.Capabilities)[0].ID.String()}, tasks[0].Capabilities.Tools)
}

// Emits one Horizon Agent and Task when Experiments share logical objects.
func TestExporterDeduplicatesSharedAgentsAndTasks(t *testing.T) {
	taskID := ulid.Make()
	agentID := ulid.Make()
	first := newProjectionExperiment()
	first.Task.ID = taskID
	first.Task.Agent.ID = agentID
	second := newProjectionExperiment()
	second.ID = ulid.Make()
	second.Task = first.Task
	second.Model = first.Model
	st := openMockExperimentStore(t, first, second)

	exporter, err := Export(context.Background(), st, []ulid.ULID{second.ID, first.ID})
	require.NoError(t, err)

	agents, tasks := collectExport(exporter)
	require.Len(t, agents, 1)
	require.Len(t, tasks, 1)
}

// Produces identical projected output regardless of input Experiment order.
func TestExporterProducesDeterministicOutput(t *testing.T) {
	first := newProjectionExperiment()
	second := newProjectionExperiment()
	second.ID = ulid.Make()
	st := openMockExperimentStore(t, first, second)

	forward, err := Export(context.Background(), st, []ulid.ULID{first.ID, second.ID})
	require.NoError(t, err)
	reverse, err := Export(context.Background(), st, []ulid.ULID{second.ID, first.ID})
	require.NoError(t, err)

	forwardData, err := json.Marshal(exportContents(forward))
	require.NoError(t, err)
	reverseData, err := json.Marshal(exportContents(reverse))
	require.NoError(t, err)
	require.Equal(t, forwardData, reverseData)
}

// Writes an archive that the Horizon ZIP loader can read back successfully.
func TestExporterWritesArchiveCompatibleWithHorizonLoader(t *testing.T) {
	experiment := newProjectionExperiment()
	st := openMockExperimentStore(t, experiment)
	exporter, err := Export(context.Background(), st, []ulid.ULID{experiment.ID})
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "horizon.zip")
	out, err := archive.Open(path, archive.ModeWrite)
	require.NoError(t, err)
	require.NoError(t, horizon.Transfer(exporter, out))
	require.NoError(t, out.Close())

	in, err := archive.Open(path, archive.ModeRead)
	require.NoError(t, err)
	defer in.Close()

	var agents []*horizon.Agent
	for agent := range in.Agents() {
		agents = append(agents, agent)
	}
	var tasks []*horizon.Task
	for task := range in.Tasks() {
		tasks = append(tasks, task)
	}
	require.NoError(t, in.Err())
	require.Len(t, agents, 1)
	require.Len(t, tasks, 1)
	require.Equal(t, experiment.ID, tasks[0].ID)
}

type exportedContents struct {
	Agents []*horizon.Agent `json:"agents"`
	Tasks  []*horizon.Task  `json:"tasks"`
}

// Collects the prepared Agent and Task documents from an exporter.
func collectExport(exporter *Exporter) (agents []*horizon.Agent, tasks []*horizon.Task) {
	for agent := range exporter.Agents() {
		agents = append(agents, agent)
	}
	for task := range exporter.Tasks() {
		tasks = append(tasks, task)
	}
	return agents, tasks
}

// Collects exporter output into a value suitable for deterministic comparison.
func exportContents(exporter *Exporter) exportedContents {
	agents, tasks := collectExport(exporter)
	return exportedContents{Agents: agents, Tasks: tasks}
}

// Returns an Experiment fixture with all Horizon projection associations loaded.
func newProjectionExperiment() *models.Experiment {
	return &models.Experiment{
		BaseModel: tidal.BaseModel{ID: ulid.Make()},
		Name:      "Experiment",
		Status:    enum.ExperimentStatusReview,
		Capabilities: &models.ExperimentCapabilities{
			{
				Type: resource.IntegrationTool,
				ID:   ulid.Make(),
			},
		},
		Prompts: fields.NullJSONB{
			JSONB: fields.JSONB(`[{"index":0,"role":"user","template":"Hello","renderer":"go"}]`),
			Valid: true,
		},
		Model: &models.Model{
			Slug: "model",
		},
		InputSchema: &models.Schema{
			Name: "input",
		},
		OutputSchema: &models.Schema{
			Name: "output",
		},
		Task: &models.Task{
			BaseModel: tidal.BaseModel{ID: ulid.Make()},
			Name:      "Task",
			Slug:      "task",
			Agent: &models.Agent{
				BaseModel: tidal.BaseModel{ID: ulid.Make()},
				Name:      "Agent",
				Slug:      "agent",
				Description: sql.NullString{
					String: "Agent description",
					Valid:  true,
				},
			},
		},
	}
}

// Opens a mock store that returns the supplied Experiments by ID.
func openMockExperimentStore(t *testing.T, experiments ...*models.Experiment) *store.Store {
	t.Helper()

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, st.Close())
	})

	byID := make(map[ulid.ULID]*models.Experiment, len(experiments))
	for _, experiment := range experiments {
		byID[experiment.ID] = experiment
	}
	backend.OnRetrieveExperiment = func(arg sql.NamedArg) (*models.Experiment, error) {
		return byID[arg.Value.(ulid.ULID)], nil
	}
	return st
}
