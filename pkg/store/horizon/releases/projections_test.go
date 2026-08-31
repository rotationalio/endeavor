package releases

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Rejects projector creation when required Release associations are missing.
func TestNewProjectorRequiresAssociations(t *testing.T) {
	tests := []struct {
		name    string
		release *models.Release
		want    error
	}{
		{
			name: "release",
			want: ErrReleaseNil,
		},
		{
			name:    "task",
			release: &models.Release{},
			want:    ErrTaskNil,
		},
		{
			name: "agent",
			release: &models.Release{
				Task: &models.Task{},
			},
			want: ErrAgentNil,
		},
		{
			name: "environment",
			release: &models.Release{
				Task: &models.Task{
					Agent: &models.Agent{},
				},
			},
			want: ErrEnvironmentNil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewProjector(tc.release)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

// Rehydrates the Horizon task snapshot and applies Release metadata.
func TestProjectorTask(t *testing.T) {
	release := newProjectionRelease()
	projector, err := NewProjector(release)
	require.NoError(t, err)

	task, err := projector.Task()
	require.NoError(t, err)
	require.Equal(t, "snapshot-task", task.Slug)
	require.Equal(t, "Snapshot Task", task.Name)
	require.Equal(t, release.Version, task.Version)
}

// Projects the Agent, environment, and environment-scoped Release.
func TestProjectorAgent(t *testing.T) {
	release := newProjectionRelease()
	projector, err := NewProjector(release)
	require.NoError(t, err)

	agent, err := projector.Agent()
	require.NoError(t, err)
	require.Equal(t, release.Task.Agent.ID, agent.ID)
	require.Equal(t, release.Task.Agent.Name, agent.Name)
	require.Len(t, agent.Environments, 1)
	require.Equal(t, release.Environment.ID, agent.Environments[0].ID)
	require.Len(t, agent.Environments[0].Tasks, 1)
	require.Equal(t, release.ID, agent.Environments[0].Tasks[0].ID)
	require.Equal(t, release.Version, agent.Environments[0].Tasks[0].Version)
}

// Returns a release fixture for projection tests.
func newProjectionRelease() *models.Release {
	return &models.Release{
		BaseModel: tidal.BaseModel{ID: ulid.Make()},
		Version:   semver.MustParse("2.0.0"),
		Horizon: fields.JSONB(`{
			"slug": "snapshot-task",
			"name": "Snapshot Task",
			"description": "Snapshot description"
		}`),
		Task: &models.Task{
			Slug:        "task",
			Name:        "Task",
			Description: sql.NullString{String: "Task description", Valid: true},
			Agent: &models.Agent{
				BaseModel: tidal.BaseModel{ID: ulid.Make()},
				Name:      "Agent",
				Slug:      "agent",
			},
		},
		Environment: &models.Environment{
			BaseModel: tidal.BaseModel{ID: ulid.Make()},
			Name:      "Production",
			Slug:      "production",
			Version:   sql.NullString{String: "1.0.0", Valid: true},
		},
	}
}
