package api_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Experiment Validation
//============================================================================

// Reserves coverage for validating complete experiment payloads.
func TestExperiment_Validate(t *testing.T) {}

// Verifies capability selections preserve their values through a round trip.
func TestExperimentCapabilities_RoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		api   *api.ExperimentCapabilities
		model *models.ExperimentCapabilities
	}{
		{
			name:  "nil",
			api:   nil,
			model: nil,
		},
		{
			name:  "empty",
			api:   &api.ExperimentCapabilities{},
			model: &models.ExperimentCapabilities{},
		},
		{
			name: "one of each type",
			api: &api.ExperimentCapabilities{
				{
					Type: resource.IntegrationPrompt,
					ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
				},
				{
					Type: resource.IntegrationResource,
					ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
				},
				{
					Type: resource.IntegrationTool,
					ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
				},
			},
			model: &models.ExperimentCapabilities{
				{
					Type: resource.IntegrationPrompt,
					ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
				},
				{
					Type: resource.IntegrationResource,
					ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
				},
				{
					Type: resource.IntegrationTool,
					ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := test.api.Model()
			require.Equal(t, test.model, model)
			require.Equal(t, test.api, api.NewExperimentCapabilities(model))
		})
	}
}

func TestExperiment_ListWrapper(t *testing.T) {
	// TODO: implement this?
}

// Verifies capability selections are decoded correctly when omitted, empty, or populated.
func TestExperiment_CapabilitiesJSON(t *testing.T) {
	t.Run("Omitted", func(t *testing.T) {
		var experiment api.Experiment
		require.NoError(t, json.Unmarshal([]byte(`{}`), &experiment))
		require.Nil(t, experiment.Capabilities)
	})

	t.Run("Empty", func(t *testing.T) {
		var experiment api.Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"capabilities":[]}`), &experiment))
		require.NotNil(t, experiment.Capabilities)
		require.Empty(t, *experiment.Capabilities)
	})

	t.Run("Typed", func(t *testing.T) {
		var experiment api.Experiment
		require.NoError(t, json.Unmarshal([]byte(`{"capabilities":[
			{"type":"integration_prompt","id":"01M0G0FEE79S3V2RGAJ6EH27G5"},
			{"type":"integration_resource","id":"01M0G0FM87CNFVS90VFGST0395"},
			{"type":"integration_tool","id":"01M0G0FSXK82KDHCG4BFTP28BF"}
		]}`), &experiment))
		require.Equal(t, &api.ExperimentCapabilities{
			{
				Type: resource.IntegrationPrompt,
				ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
			},
			{
				Type: resource.IntegrationResource,
				ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
			},
			{
				Type: resource.IntegrationTool,
				ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
			},
		}, experiment.Capabilities)
	})
}

// Verifies normalization removes zero-valued capability entries while preserving an explicit empty selection.
func TestExperiment_Normalize(t *testing.T) {
	t.Run("Capabilities", func(t *testing.T) {

		t.Run("RemoveZeroValuedCapabilities", func(t *testing.T) {
			e := &api.Experiment{
				Capabilities: &api.ExperimentCapabilities{
					{},
					{
						Type: resource.IntegrationPrompt,
						ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
					},
					{},
					{},
					{
						Type: resource.IntegrationResource,
						ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
					},
					{
						Type: resource.IntegrationTool,
						ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
					},
					{},
					{},
					{},
				},
			}
			e.Normalize()

			expected := api.ExperimentCapabilities{
				{
					Type: resource.IntegrationPrompt,
					ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
				},
				{
					Type: resource.IntegrationResource,
					ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
				},
				{
					Type: resource.IntegrationTool,
					ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
				},
			}
			require.Equal(t, &expected, e.Capabilities)
		})

		t.Run("EmptyIsPreserved", func(t *testing.T) {
			capabilities := api.ExperimentCapabilities{
				{}, {}, {}, {}, {}, {},
			}
			e := &api.Experiment{
				Capabilities: &capabilities,
			}
			e.Normalize()
			require.NotNil(t, e.Capabilities)
			require.Empty(t, *e.Capabilities)
		})
	})
}

// Verifies experiment validation reports malformed capability selections.
func TestExperiment_ValidateCapabilities(t *testing.T) {
	tests := []struct {
		name         string
		capabilities *api.ExperimentCapabilities
		wantErr      bool
	}{
		{
			name:         "nil",
			capabilities: nil,
		},
		{
			name:         "empty",
			capabilities: &api.ExperimentCapabilities{},
		},
		{
			name: "one of each supported type",
			capabilities: &api.ExperimentCapabilities{
				{
					Type: resource.IntegrationPrompt,
					ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
				},
				{
					Type: resource.IntegrationResource,
					ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
				},
				{
					Type: resource.IntegrationTool,
					ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
				},
			},
		},
		{
			name: "missing id",
			capabilities: &api.ExperimentCapabilities{
				{Type: resource.IntegrationTool},
			},
			wantErr: true,
		},
		{
			name: "missing type",
			capabilities: &api.ExperimentCapabilities{
				{ID: ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF")},
			},
			wantErr: true,
		},
		{
			name: "unsupported type",
			capabilities: &api.ExperimentCapabilities{
				{
					Type: resource.Generation,
					ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
				},
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			experiment := &api.Experiment{Capabilities: test.capabilities}
			if test.wantErr {
				require.Error(t, experiment.Validate(http.MethodPatch))
			} else {
				require.NoError(t, experiment.Validate(http.MethodPatch))
			}
		})
	}
}

// Verifies each supported capability type accepts an ID and rejects missing or invalid values.
func TestExperimentCapabilities_Validate(t *testing.T) {
	t.Run("InvalidType", func(t *testing.T) {
		testCases := []struct {
			capability *api.ExperimentCapability
			expected   *errors.FieldError
		}{
			{
				capability: &api.ExperimentCapability{},
				expected:   errors.IncorrectField("type", "invalid capability type").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.Generation,
					ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
				},
				expected: errors.IncorrectField("type", "invalid capability type").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.IntegrationPrompt,
				},
				expected: errors.MissingField("id").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.IntegrationResource,
				},
				expected: errors.MissingField("id").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.IntegrationTool,
				},
				expected: errors.MissingField("id").SubfieldArray("capabilities", 7),
			},
		}

		for _, testCase := range testCases {
			require.Equal(t, testCase.expected, testCase.capability.Validate(7, http.MethodPost))
			require.Equal(t, testCase.expected, testCase.capability.Validate(7, http.MethodPatch))
			require.Equal(t, testCase.expected, testCase.capability.Validate(7, http.MethodPut))
		}
	})

	t.Run("Valid", func(t *testing.T) {
		tests := api.ExperimentCapabilities{
			{
				Type: resource.IntegrationPrompt,
				ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
			},
			{
				Type: resource.IntegrationResource,
				ID:   ulid.MustParse("01M0G0FM87CNFVS90VFGST0395"),
			},
			{
				Type: resource.IntegrationTool,
				ID:   ulid.MustParse("01M0G0FSXK82KDHCG4BFTP28BF"),
			},
		}

		for i, tc := range tests {
			require.Nil(t, tc.Validate(i, http.MethodPost))
			require.Nil(t, tc.Validate(i, http.MethodPatch))
			require.Nil(t, tc.Validate(i, http.MethodPut))
		}
	})
}

// TestExperiment_PatchContextType verifies draft patches only change context_type when
// the request intends to: overview/prompts omit both fields and must not wipe a saved
// value; the model form can set it, and clear it only for non-text input modalities.
func TestExperiment_PatchContextType(t *testing.T) {
	t.Parallel()

	saved := sql.NullString{String: "application/json", Valid: true}

	t.Run("OverviewOrPromptsOmitDoesNotClear", func(t *testing.T) {
		experiment := &models.Experiment{
			Status:      enum.ExperimentStatusDraft,
			ContextType: saved,
		}
		require.NoError(t, (&api.Experiment{
			Name: "Updated name",
		}).Patch(experiment))
		require.Equal(t, saved, experiment.ContextType)
	})

	t.Run("ModelFormSetsContextType", func(t *testing.T) {
		experiment := &models.Experiment{
			Status:        enum.ExperimentStatusDraft,
			ContextType:   sql.NullString{},
			InputModality: modality.Text,
		}
		require.NoError(t, (&api.Experiment{
			ContextType:   "text/plain",
			InputModality: modality.Text,
		}).Patch(experiment))
		require.Equal(t, sql.NullString{String: "text/plain", Valid: true}, experiment.ContextType)
	})

	t.Run("TextModalityEmptyContextTypeDoesNotClear", func(t *testing.T) {
		experiment := &models.Experiment{
			Status:        enum.ExperimentStatusDraft,
			ContextType:   saved,
			InputModality: modality.Text,
		}
		require.NoError(t, (&api.Experiment{
			InputModality: modality.Text,
		}).Patch(experiment))
		require.Equal(t, saved, experiment.ContextType)
	})

	t.Run("ModelFormClearsContextTypeForNonText", func(t *testing.T) {
		experiment := &models.Experiment{
			Status:        enum.ExperimentStatusDraft,
			ContextType:   saved,
			InputModality: modality.Text,
		}
		require.NoError(t, (&api.Experiment{
			InputModality: modality.Image,
		}).Patch(experiment))
		require.Equal(t, sql.NullString{}, experiment.ContextType)
	})
}
