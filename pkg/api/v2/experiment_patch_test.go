package api

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

func TestExperimentPatchPresence(t *testing.T) {
	newModel := func() *models.Experiment {
		return &models.Experiment{
			Status:         enum.ExperimentStatusDraft,
			InputTypes:     nullStringArray([]string{"text/plain"}),
			InputModality:  modality.Text,
			OutputTypes:    nullStringArray([]string{"application/json"}),
			OutputModality: modality.Text,
		}
	}

	t.Run("omitted modality fields are unchanged", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"name":"renamed"}`), &in))

		experiment := newModel()
		require.NoError(t, in.Patch(experiment))
		require.Equal(t, "renamed", experiment.Name)
		require.Equal(t, modality.Text, experiment.InputModality)
		require.Equal(t, modality.Text, experiment.OutputModality)
		require.True(t, experiment.InputTypes.Valid)
		require.True(t, experiment.OutputTypes.Valid)
	})

	t.Run("empty modality fields clear the stored values", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"input_types":[],"input_modality":[],"output_types":[],"output_modality":[]}`), &in))

		experiment := newModel()
		require.NoError(t, in.Patch(experiment))
		require.True(t, experiment.InputModality.IsZero())
		require.True(t, experiment.OutputModality.IsZero())
		require.False(t, experiment.InputTypes.Valid)
		require.False(t, experiment.OutputTypes.Valid)
	})

	t.Run("omitted description is unchanged", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"input_modality":["text"]}`), &in))

		experiment := newModel()
		experiment.Description = nullString("keep me")
		require.NoError(t, in.Patch(experiment))
		require.Equal(t, "keep me", experiment.Description.String)
	})

	t.Run("empty description clears the stored value", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"description":""}`), &in))

		experiment := newModel()
		experiment.Description = nullString("clear me")
		require.NoError(t, in.Patch(experiment))
		require.False(t, experiment.Description.Valid)
	})

	t.Run("empty context type clears the stored value", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"context_type":"","input_modality":["text"]}`), &in))

		experiment := newModel()
		experiment.ContextType = nullString("application/json")
		require.NoError(t, in.Patch(experiment))
		require.False(t, experiment.ContextType.Valid)
	})

	t.Run("omitted context type is unchanged", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"name":"renamed"}`), &in))

		experiment := newModel()
		experiment.ContextType = nullString("application/json")
		require.NoError(t, in.Patch(experiment))
		require.Equal(t, "application/json", experiment.ContextType.String)
	})

	t.Run("omitted model is unchanged", func(t *testing.T) {
		var in Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"name":"renamed"}`), &in))

		experiment := newModel()
		experiment.ModelID.Valid = true
		require.NoError(t, in.Patch(experiment))
		require.True(t, experiment.ModelID.Valid)
	})
}
