package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

//============================================================================
// Experiment Validation
//============================================================================

// TODO: Reserves coverage for validating complete experiment payloads.
func TestExperiment_Validate(t *testing.T) {}

func TestExperimentFormats(t *testing.T) {
	image := api.ExperimentFormat{Icon: "fa-image", Modality: "Image", ContentType: "image/jpeg"}
	text := api.ExperimentFormat{Icon: "fa-align-left", Modality: "Text", ContentType: "text/plain"}
	tests := []struct {
		name       string
		inputTypes []string
		want       []api.ExperimentFormat
	}{
		{"mixed inputs and separate context", []string{"image/jpeg"}, []api.ExperimentFormat{image, text}},
		{"context already in input types", []string{"image/jpeg", "text/plain"}, []api.ExperimentFormat{image, text}},
		{"missing input types", nil, []api.ExperimentFormat{text, {Icon: "fa-image", Modality: "Image"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e := &api.Experiment{
				ContextType:    "text/plain",
				InputTypes:     test.inputTypes,
				InputModality:  modality.Text | modality.Image,
				OutputTypes:    []string{"text/plain"},
				OutputModality: modality.Text,
			}
			require.Equal(t, test.want, e.InputFormats(), "each input should pair its icon and modality with the available MIME type")
			require.Equal(t, []api.ExperimentFormat{text}, e.OutputFormats(), "the output MIME type should have its own group")
		})
	}
}

func TestExperimentOutputFormatsWithUnmatchedMIMEType(t *testing.T) {
	e := &api.Experiment{
		OutputTypes:    []string{"application/json"},
		OutputModality: modality.Image,
	}
	want := []api.ExperimentFormat{
		{Icon: "fa-file", ContentType: "application/json"},
		{Icon: "fa-image", Modality: "Image"},
	}
	require.Equal(t, want, e.OutputFormats(), "the MIME type should appear without a modality label and the configured modality should still appear")
}

// Both legacy template fields and current content fields must remain visible in the API.
func TestNewExperimentDecodesPromptFormats(t *testing.T) {
	tests := []struct {
		name     string
		stored   string
		expected string
	}{
		{
			name:     "legacy template field",
			stored:   `[{"index":0,"role":"system","template":"Legacy prompt","renderer":"go"}]`,
			expected: "Legacy prompt",
		},
		{
			name:     "current content field",
			stored:   `[{"index":0,"role":"system","content":"Current prompt","renderer":"go"}]`,
			expected: "Current prompt",
		},
		{
			name:     "current content takes precedence",
			stored:   `[{"index":0,"role":"system","content":"Current prompt","template":"Legacy prompt","renderer":"go"}]`,
			expected: "Current prompt",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stored := &models.Experiment{
				Prompts: fields.NullJSONB{JSONB: fields.JSONB(test.stored), Valid: true},
			}

			got := api.NewExperiment(stored)
			require.Len(t, got.Prompts, 1)
			require.Equal(t, prompts.RoleSystem, got.Prompts[0].Role)
			require.Equal(t, test.expected, got.Prompts[0].Template)
		})
	}
}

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
			expected   *validation.FieldError
		}{
			{
				capability: &api.ExperimentCapability{},
				expected:   validation.Incorrect("type", "invalid capability type").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.Generation,
					ID:   ulid.MustParse("01M0G0FEE79S3V2RGAJ6EH27G5"),
				},
				expected: validation.Incorrect("type", "invalid capability type").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.IntegrationPrompt,
				},
				expected: validation.Missing("id").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.IntegrationResource,
				},
				expected: validation.Missing("id").SubfieldArray("capabilities", 7),
			},
			{
				capability: &api.ExperimentCapability{
					Type: resource.IntegrationTool,
				},
				expected: validation.Missing("id").SubfieldArray("capabilities", 7),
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

// Verifies Experiment list filters merge identifiers and include state and
// lifecycle timestamp constraints.
func TestExperimentListQueryFilterOptions(t *testing.T) {
	after := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	before := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)

	query := api.ExperimentListQuery{
		TaskIDs:        []ulid.ULID{ulid.Make(), ulid.Make()},
		Statuses:       []enum.ExperimentStatus{enum.ExperimentStatusReview},
		CreatedAfter:   after,
		CreatedBefore:  before,
		ModifiedAfter:  after,
		ModifiedBefore: before,
	}

	clause := query.Filter("-created").Clause()
	require.Contains(t, clause, "task_id IN")
	require.Contains(t, clause, "status IN")
	require.Contains(t, clause, "created >=")
	require.Contains(t, clause, "created <=")
	require.Contains(t, clause, "modified >=")
	require.Contains(t, clause, "modified <=")
	require.Len(t, query.TaskIDs, 2)
}
