package experiment

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/semver"
)

// Rejects projector creation when required Experiment associations are missing.
func TestNewProjectorRequiresAssociations(t *testing.T) {
	tests := []struct {
		name       string
		experiment *models.Experiment
		want       error
	}{
		{
			name: "experiment",
			want: ErrExperimentNil,
		},
		{
			name:       "task",
			experiment: &models.Experiment{},
			want:       ErrTaskNil,
		},
		{
			name: "agent",
			experiment: &models.Experiment{
				Task: &models.Task{},
			},
			want: ErrAgentNil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewProjector(tc.experiment)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

// Projects the complete Experiment configuration into a Horizon task.
func TestProjectorTask(t *testing.T) {
	experiment := newProjectionExperiment()
	projector, err := NewProjector(experiment)
	require.NoError(t, err)

	task, err := projector.Task()
	require.NoError(t, err)
	require.Equal(t, experiment.ID, task.ID)
	require.Equal(t, experiment.Task.Slug, task.Slug)
	require.Equal(t, experiment.Model.Slug, task.Model.Slug)
	require.Equal(t, experiment.InputSchema.Name, task.Input.Name)
	require.Equal(t, experiment.OutputSchema.Name, task.Output.Name)
	require.Equal(t, []string{(*experiment.Capabilities)[0].ID.String()}, task.Capabilities.Tools)
	require.Len(t, task.Prompts, 1)
}

// Projects the Experiment's associated Task Agent into a Horizon Agent.
func TestProjectorAgent(t *testing.T) {
	experiment := newProjectionExperiment()
	projector, err := NewProjector(experiment)
	require.NoError(t, err)

	agent, err := projector.Agent()
	require.NoError(t, err)
	require.Equal(t, experiment.Task.Agent.ID, agent.ID)
	require.Equal(t, experiment.Task.Agent.Name, agent.Name)
	require.Equal(t, experiment.Task.Agent.Description.String, agent.Description)
	require.Len(t, agent.Environments, 1)
	require.Equal(t, endpoints.DefaultHorizonEnv(), agent.Environments[0].Slug)
	require.Equal(t, endpoints.DefaultHorizonEnv(), agent.Environments[0].Name)
	require.Equal(t, semver.MustParse("0.0.0"), agent.Environments[0].Version)
	require.Len(t, agent.Environments[0].Tasks, 1)
	require.Equal(t, experiment.ID, agent.Environments[0].Tasks[0].ID)
	require.Equal(t, experiment.Task.Slug, agent.Environments[0].Tasks[0].Slug)
	require.Equal(t, semver.MustParse("0.0.0"), agent.Environments[0].Tasks[0].Version)
}
