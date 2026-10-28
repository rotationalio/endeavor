package api_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// A capabilities-only PATCH must not change configuration fields such as parameters,
// even when the experiment is still in draft mode.
func TestExperimentPatchCapabilitiesOnlyPreservesParameters(t *testing.T) {
	experiment := &models.Experiment{
		Name:   "Original",
		Status: enum.ExperimentStatusDraft,
		Parameters: fields.NullJSONB{
			JSONB: fields.JSONB(`{"temperature":0.2}`),
			Valid: true,
		},
	}

	capabilities := api.ExperimentCapabilities{}
	patch := api.ExperimentPatch{Capabilities: &capabilities}

	require.NoError(t, patch.ValidateForStatus(experiment.Status))
	require.NoError(t, patch.Patch(experiment))

	require.True(t, experiment.Parameters.Valid, "parameters must survive a capabilities-only patch")
	require.Equal(t, "Original", experiment.Name)
	require.Equal(t, enum.ExperimentStatusDraft, experiment.Status)
	require.NotNil(t, experiment.Capabilities)
}

// Validate normalizes the body so that the stored values match what was validated.
func TestExperimentPatchNormalize(t *testing.T) {
	name, slug, description := "  Spaced Name  ", "  spaced-slug  ", "  padded  "
	capabilities := api.ExperimentCapabilities{{}}
	patch := api.ExperimentPatch{
		Name:         &name,
		Slug:         &slug,
		Description:  &description,
		Capabilities: &capabilities,
	}

	require.NoError(t, patch.Validate())
	require.Equal(t, "Spaced Name", *patch.Name)
	require.Equal(t, "spaced-slug", *patch.Slug)
	require.Equal(t, "padded", *patch.Description)
	require.Empty(t, *patch.Capabilities)
}

// A whitespace-only name is empty after normalization and must still be rejected.
func TestExperimentPatchNormalizeRejectsBlankName(t *testing.T) {
	name := "   "
	patch := api.ExperimentPatch{Name: &name}
	validation.RequireValidationFields(t, patch.Validate(), "name")
}

// A model ID sent as a JSON string sets the model, and the zero ULID clears it.
func TestExperimentPatchModelID(t *testing.T) {
	modelID := ulid.Make()
	var set api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"model_id":"`+modelID.String()+`"}`), &set))
	require.NotNil(t, set.ModelID)

	experiment := &models.Experiment{Status: enum.ExperimentStatusDraft}
	require.NoError(t, set.Patch(experiment))
	require.True(t, experiment.ModelID.Valid)
	require.Equal(t, modelID, experiment.ModelID.ULID)

	// Clearing with the zero ULID, a blank string (sent by the form), or null all unset the model.
	for _, body := range []string{
		`{"model_id":"00000000000000000000000000"}`,
		`{"model_id":""}`,
		`{"model_id":null}`,
	} {
		experiment.ModelID = ulid.NullULID{ULID: modelID, Valid: true}
		var clear api.ExperimentPatch
		require.NoError(t, json.Unmarshal([]byte(body), &clear), body)
		require.NoError(t, clear.Patch(experiment), body)
		require.False(t, experiment.ModelID.Valid, body)
	}

	// An absent model_id leaves the existing model unchanged.
	experiment.ModelID = ulid.NullULID{ULID: modelID, Valid: true}
	var absent api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"name":"x"}`), &absent))
	require.Nil(t, absent.ModelID)
	require.NoError(t, absent.Patch(experiment))
	require.True(t, experiment.ModelID.Valid)
	require.Equal(t, modelID, experiment.ModelID.ULID)

	// A malformed ULID is still rejected.
	var bad api.ExperimentPatch
	require.Error(t, json.Unmarshal([]byte(`{"model_id":"not-a-ulid"}`), &bad))
}

// Every read-only field sent on a non-draft experiment must be reported, not just the last.
func TestExperimentPatchValidateForStatusReportsAllReadOnlyFields(t *testing.T) {
	renderer := render.Go
	patch := api.ExperimentPatch{
		Renderer: &renderer,
		Prompts:  []*api.Prompt{},
	}
	validation.RequireValidationFields(t, patch.ValidateForStatus(enum.ExperimentStatusReady), "renderer", "prompts")
}
