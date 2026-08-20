package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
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
