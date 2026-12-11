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

// A tools-only PATCH must not send or change the model ID or parameters. If the tools
// filter out the current model, the browser then saves a blank model selection, which is
// covered by TestExperimentPatchParametersClear.
func TestExperimentPatchCapabilitiesOnlyPreservesParameters(t *testing.T) {
	modelID := ulid.Make()
	experiment := &models.Experiment{
		Name:    "Original",
		Status:  enum.ExperimentStatusDraft,
		ModelID: ulid.NullULID{ULID: modelID, Valid: true},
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
	// The selected model must also survive; the capability filter in the UI does not clear it here.
	require.True(t, experiment.ModelID.Valid, "model must survive a capabilities-only patch")
	require.Equal(t, modelID, experiment.ModelID.ULID)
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
	require.True(t, set.ModelID.Set)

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
	require.False(t, absent.ModelID.Set)
	require.NoError(t, absent.Patch(experiment))
	require.True(t, experiment.ModelID.Valid)
	require.Equal(t, modelID, experiment.ModelID.ULID)

	// A malformed ULID is still rejected.
	var bad api.ExperimentPatch
	require.Error(t, json.Unmarshal([]byte(`{"model_id":"not-a-ulid"}`), &bad))
}

// An output schema ID sent as a JSON string sets the schema, and zero/blank/null clears it.
func TestExperimentPatchOutputSchemaID(t *testing.T) {
	schemaID := ulid.Make()
	var set api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"output_schema_id":"`+schemaID.String()+`"}`), &set))
	require.True(t, set.OutputSchemaID.Set)
	require.NoError(t, set.Validate())

	experiment := &models.Experiment{Status: enum.ExperimentStatusDraft}
	require.NoError(t, set.Patch(experiment))
	require.True(t, experiment.OutputSchemaID.Valid)
	require.Equal(t, schemaID, experiment.OutputSchemaID.ULID)

	// Clearing with the zero ULID, a blank string, or null all unset the output schema.
	for _, body := range []string{
		`{"output_schema_id":"00000000000000000000000000"}`,
		`{"output_schema_id":""}`,
		`{"output_schema_id":null}`,
	} {
		experiment.OutputSchemaID = ulid.NullULID{ULID: schemaID, Valid: true}
		var clear api.ExperimentPatch
		require.NoError(t, json.Unmarshal([]byte(body), &clear), body)
		require.NoError(t, clear.Validate(), body)
		require.NoError(t, clear.Patch(experiment), body)
		require.False(t, experiment.OutputSchemaID.Valid, body)
	}

	// An absent output_schema_id leaves the existing output schema unchanged.
	experiment.OutputSchemaID = ulid.NullULID{ULID: schemaID, Valid: true}
	var absent api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"name":"x"}`), &absent))
	require.False(t, absent.OutputSchemaID.Set)
	require.NoError(t, absent.Patch(experiment))
	require.True(t, experiment.OutputSchemaID.Valid)
	require.Equal(t, schemaID, experiment.OutputSchemaID.ULID)

	// Non-draft experiments reject output_schema_id as read-only.
	validation.RequireValidationFields(t, set.ValidateForStatus(enum.ExperimentStatusReady), "output_schema_id")

	// A malformed ULID is still rejected.
	var bad api.ExperimentPatch
	require.Error(t, json.Unmarshal([]byte(`{"output_schema_id":"not-a-ulid"}`), &bad))
}

// An empty parameters object clears the stored parameters, while an absent key leaves them.
func TestExperimentPatchParametersClear(t *testing.T) {
	experiment := &models.Experiment{
		Status:     enum.ExperimentStatusDraft,
		Parameters: fields.NullJSONB{JSONB: fields.JSONB(`{"max_tokens":1000}`), Valid: true},
	}

	var absent api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"name":"x"}`), &absent))
	require.NoError(t, absent.Patch(experiment))
	require.True(t, experiment.Parameters.Valid, "absent parameters must leave the stored value")

	var empty api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"parameters":{}}`), &empty))
	require.NoError(t, empty.Patch(experiment))
	require.False(t, experiment.Parameters.Valid, "empty parameters must clear the stored value")

	// Saving a blank model selection clears the model and its parameters.
	experiment.Parameters = fields.NullJSONB{JSONB: fields.JSONB(`{"max_tokens":1000}`), Valid: true}
	experiment.ModelID = ulid.NullULID{ULID: ulid.Make(), Valid: true}
	var cleared api.ExperimentPatch
	require.NoError(t, json.Unmarshal([]byte(`{"model_id":""}`), &cleared))
	require.NoError(t, cleared.Patch(experiment))
	require.False(t, experiment.ModelID.Valid)
	require.False(t, experiment.Parameters.Valid, "clearing the model must clear its parameters")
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
