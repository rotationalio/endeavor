package releases

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/archive"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Rejects export requests that do not identify any Releases.
func TestExportRequiresReleaseIDs(t *testing.T) {
	_, err := Export(context.Background(), nil, nil)
	require.ErrorIs(t, err, ErrReleaseIDsRequired)
}

// Deduplicates and sorts Release IDs while rejecting zero IDs.
func TestExportNormalizesReleaseIDs(t *testing.T) {
	first := ulid.Make()
	second := ulid.Make()

	normalized, err := normalizeIDs([]ulid.ULID{second, first, second})
	require.NoError(t, err)
	require.Len(t, normalized, 2)
	require.Contains(t, normalized, first)
	require.Contains(t, normalized, second)
	require.Less(t, normalized[0].Compare(normalized[1]), 0)

	_, err = normalizeIDs([]ulid.ULID{ulid.Zero})
	require.ErrorIs(t, err, ErrReleaseIDZero)
}

// Prepares an exporter with the selected Release data loaded from the store.
func TestExportPreparesExporter(t *testing.T) {
	release := newProjectionRelease()
	st := openMockReleaseStore(t, release)

	exporter, err := Export(context.Background(), st, []ulid.ULID{release.ID})
	require.NoError(t, err)
	require.Equal(t, []ulid.ULID{release.ID}, exporter.IDs)

	agents, tasks := collectExport(exporter)
	require.Len(t, agents, 1)
	require.Len(t, tasks, 1)
}

// Projects selected Release data into Horizon agent and task documents.
func TestExporterProjectsSelectedReleases(t *testing.T) {
	release := newProjectionRelease()
	st := openMockReleaseStore(t, release)

	exporter, err := Export(context.Background(), st, []ulid.ULID{release.ID})
	require.NoError(t, err)

	agents, tasks := collectExport(exporter)
	require.Equal(t, release.Task.Agent.ID, agents[0].ID)
	require.Equal(t, release.Environment.ID, agents[0].Environments[0].ID)
	require.Equal(t, release.ID, agents[0].Environments[0].Tasks[0].ID)
	require.Equal(t, release.Version, agents[0].Environments[0].Tasks[0].Version)
	require.Equal(t, release.Version, tasks[0].Version)
}

// Emits one Horizon agent and task when Releases share those logical objects.
func TestExporterDeduplicatesAgentsAndTasks(t *testing.T) {
	first := newProjectionRelease()
	first.Version = semver.MustParse("1.0.0")
	second := newProjectionRelease()
	second.ID = ulid.Make()
	second.Version = semver.MustParse("2.0.0")
	second.Task = first.Task
	second.Environment = first.Environment
	st := openMockReleaseStore(t, first, second)

	exporter, err := Export(context.Background(), st, []ulid.ULID{second.ID, first.ID})
	require.NoError(t, err)

	agents, tasks := collectExport(exporter)
	require.Len(t, agents, 1)
	require.Len(t, tasks, 1)
	require.Len(t, agents[0].Environments, 1)
	require.Len(t, agents[0].Environments[0].Tasks, 2)
	require.Equal(t, first.Version, agents[0].Environments[0].Tasks[0].Version)
	require.Equal(t, second.Version, agents[0].Environments[0].Tasks[1].Version)
}

// Produces identical projected output regardless of input Release order.
func TestExporterProducesDeterministicOutput(t *testing.T) {
	first := newProjectionRelease()
	second := newProjectionRelease()
	second.ID = ulid.Make()
	st := openMockReleaseStore(t, first, second)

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
func TestExporterWritesCompassArchiveCompatibleWithHorizonLoader(t *testing.T) {
	release := newProjectionRelease()
	st := openMockReleaseStore(t, release)
	exporter, err := Export(context.Background(), st, []ulid.ULID{release.ID})
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "compass.zip")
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
	require.Equal(t, release.Task.Agent.ID, agents[0].ID)
	require.Equal(t, release.ID, agents[0].Environments[0].Tasks[0].ID)
}

type exportedContents struct {
	Agents []*horizon.Agent `json:"agents"`
	Tasks  []*horizon.Task  `json:"tasks"`
}

// Collects the prepared agents and tasks from an exporter.
func collectExport(exporter *Exporter) (agents []*horizon.Agent, tasks []*horizon.Task) {
	contents := exportContents(exporter)
	return contents.Agents, contents.Tasks
}

// Collects exporter output into a value suitable for comparison.
func exportContents(exporter *Exporter) exportedContents {
	out := exportedContents{}
	for agent := range exporter.Agents() {
		out.Agents = append(out.Agents, agent)
	}
	for task := range exporter.Tasks() {
		out.Tasks = append(out.Tasks, task)
	}
	return out
}

// Opens a mock store that returns the supplied Releases by ID.
func openMockReleaseStore(t *testing.T, releases ...*models.Release) *store.Store {
	t.Helper()

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, st.Close())
	})

	byID := make(map[ulid.ULID]*models.Release, len(releases))
	for _, release := range releases {
		byID[release.ID] = release
	}
	backend.OnRetrieveRelease = func(id ulid.ULID) (*models.Release, error) {
		return byID[id], nil
	}
	return st
}
