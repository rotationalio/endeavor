package operations_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/gyro/tasks"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	tidalstore "go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Verifies staged creation skips route refresh and deployed creation refreshes
// once.
func TestCreateRelease(t *testing.T) {
	// Configure the shared store and release inputs once for both cases.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	taskID, experimentID, environmentID := ulid.Make(), ulid.Make(), ulid.Make()
	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return taskID, nil }
	backend.OnEnvironmentExists = func(sql.NamedArg) (ulid.ULID, error) { return environmentID, nil }
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return &models.Experiment{
			BaseModel:      tidal.BaseModel{ID: experimentID},
			TaskID:         taskID,
			Task:           &models.Task{Slug: "task", Name: "Task"},
			Model:          &models.Model{Slug: "provider/model"},
			InputModality:  modality.Text,
			OutputModality: modality.Text,
		}, nil
	}

	var created *models.Release
	backend.OnCreateRelease = func(release *models.Release) error {
		created = release
		release.ID = ulid.Make()
		return nil
	}
	in := &api.ReleaseCreate{
		Task:         taskID.String(),
		Experiment:   experimentID.String(),
		Environments: []string{environmentID.String()},
		Version:      "1.2.3",
	}

	t.Run("staged", func(t *testing.T) {
		// Create without deployment or a route refresh dependency.
		created = nil
		out, err := operations.CreateRelease(context.Background(), st, in, false, nil)
		require.NoError(t, err)
		require.Len(t, out.Releases, 1)
		require.NotNil(t, created)
		require.False(t, created.DeployedOn.Valid)
	})

	t.Run("deployed", func(t *testing.T) {
		// Create a live release and observe its route refresh.
		created = nil
		refreshCalls := 0
		refresh := func(context.Context) error { refreshCalls++; return nil }
		out, err := operations.CreateRelease(context.Background(), st, in, true, refresh)
		require.NoError(t, err)
		require.Len(t, out.Releases, 1)
		require.NotNil(t, created)
		require.True(t, created.DeployedOn.Valid)
		require.Equal(t, 1, refreshCalls)
	})
}

// Verifies release records returned by the store are converted to API releases.
func TestListReleases(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	releaseID, taskID, environmentID := ulid.Make(), ulid.Make(), ulid.Make()
	backend.OnListReleases = func(filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		return &releaseCursor{
			Cursor: tidalstore.Empty[*models.Release](nil),
			releases: []*models.Release{{
				BaseModel:     tidal.BaseModel{ID: releaseID},
				TaskID:        taskID,
				EnvironmentID: environmentID,
				Version:       semver.MustParse("1.2.3"),
			}},
		}, nil
	}

	list, err := operations.ListReleases(context.Background(), st, filter.Where("task_id", filter.Eq, taskID))
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, releaseID, list[0].ID)
	require.Equal(t, taskID, list[0].TaskID)
	require.Equal(t, environmentID, list[0].EnvironmentID)
	require.Equal(t, semver.MustParse("1.2.3"), list[0].Version)
}

// Verifies deployment marks a release live and refreshes its routes once.
func TestDeployRelease(t *testing.T) {
	st, release := newReleaseLifecycleFixture(t)

	// Deploy the release and observe route publication.
	refreshCalls := 0
	refresh := func(context.Context) error { refreshCalls++; return nil }
	deployed, err := operations.DeployRelease(context.Background(), st, release.ID, refresh)

	// Confirm the release is live and the route refresh ran once.
	require.NoError(t, err)
	require.True(t, deployed.IsDeployed)
	require.False(t, deployed.IsRetired)
	require.Equal(t, 1, refreshCalls)
}

// Verifies retiring a live release marks it retired and refreshes routes once.
func TestRetireRelease(t *testing.T) {
	st, release := newReleaseLifecycleFixture(t)
	release.DeployedOn = sql.NullTime{Valid: true}

	// Retire the release and observe route publication.
	refreshCalls := 0
	refresh := func(context.Context) error { refreshCalls++; return nil }
	retired, err := operations.RetireRelease(context.Background(), st, release.ID, refresh)

	// Confirm it is retired and no longer live after route publication.
	require.NoError(t, err)
	require.False(t, retired.IsDeployed)
	require.True(t, retired.IsRetired)
	require.Equal(t, 1, refreshCalls)
}

// Verifies Horizon task output is decoded for display and bare JSON strings are rejected.
func TestExtractTaskOutput(t *testing.T) {
	// Cover the string and structured output forms inside a Horizon response.
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "Horizon task response with string output",
			body: `{"model":{"slug":"weather"},"usage":{"total_tokens":12},"output":"forecast"}`,
			want: "forecast",
		},
		{
			name: "Horizon task response with structured output",
			body: `{"usage":{},"output":{"city":"Oslo","temperature":12}}`,
			want: `{"city":"Oslo","temperature":12}`,
		},
	}

	// Decode each supported body and compare its user-facing output.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := operations.ExtractTaskOutput([]byte(test.body))
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}

	// Bare JSON strings are no longer accepted instead of a Horizon response
	// envelope.
	t.Run("bare JSON string", func(t *testing.T) {
		_, err := operations.ExtractTaskOutput([]byte(`"forecast"`))
		require.Error(t, err)
	})

	// Malformed JSON should be reported instead of returned as output.
	t.Run("invalid JSON", func(t *testing.T) {
		_, err := operations.ExtractTaskOutput([]byte(`{"output":`))
		require.Error(t, err)
	})
}

type releaseCursor struct {
	tidal.Cursor[*models.Release]
	releases []*models.Release
}

func (c *releaseCursor) List() ([]*models.Release, error) {
	return c.releases, nil
}

// Prepares a release with a valid immutable snapshot for lifecycle operations.
func newReleaseLifecycleFixture(t *testing.T) (*store.Store, *models.Release) {
	t.Helper()

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	// Build the snapshot required by deployment validation.
	snapshot, err := tasks.MarshalSnapshot(&task.Task{
		Model:   task.Model{Slug: "provider/model"},
		Input:   &schema.Input{Modality: modality.Text},
		Output:  &schema.Output{Modality: modality.Text},
		Prompts: templates.Templates{},
	})
	require.NoError(t, err)
	release := &models.Release{
		BaseModel: tidal.BaseModel{ID: ulid.Make()},
		TaskID:    ulid.Make(), Task: &models.Task{Slug: "task", Agent: &models.Agent{Slug: "agent"}},
		EnvironmentID: ulid.Make(), Environment: &models.Environment{Slug: "test"},
		Version: semver.MustParse("1.0.0"), Horizon: fields.JSONB(snapshot),
	}
	backend.OnRetrieveRelease = func(ulid.ULID) (*models.Release, error) { return release, nil }
	backend.OnUpdateRelease = func(*models.Release) error { return nil }
	return st, release
}
