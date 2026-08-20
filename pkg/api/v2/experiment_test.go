package api_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Experiment Validation
//============================================================================

func TestExperiment_Validate(t *testing.T) {}

func TestExperiment_Model_RoundTrip(t *testing.T) {}

func TestExperiment_ListWrapper(t *testing.T) {}

func TestExperiment_Normalize(t *testing.T) {
	t.Run("Capabilities", func(t *testing.T) {

		t.Run("RemoveZeroValuedCapabilities", func(t *testing.T) {
			e := &api.Experiment{
				Capabilities: api.ExperimentCapabilities{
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
			require.Equal(t, expected, e.Capabilities)
		})

		t.Run("EmptyIsNil", func(t *testing.T) {
			e := &api.Experiment{
				Capabilities: api.ExperimentCapabilities{
					{}, {}, {}, {}, {}, {},
				},
			}
			e.Normalize()
			require.Nil(t, e.Capabilities)
		})
	})
}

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
