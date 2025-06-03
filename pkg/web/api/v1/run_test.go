package api_test

import (
	"testing"

	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

func TestValidateCreateRun(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs: []ulid.ULID{
				ulid.Make(),
				ulid.Make(),
			},
			PromptTemplateIDs: []ulid.ULID{
				ulid.Make(),
			},
		}
		require.NoError(t, req.Validate(), "expected valid request to pass validation")
	})

	t.Run("DuplicateModelIDs", func(t *testing.T) {
		modelID := ulid.Make()
		req := &api.CreateRunRequest{
			ModelIDs: []ulid.ULID{
				ulid.Make(),
				modelID,
				modelID,
			},
			PromptTemplateIDs: []ulid.ULID{
				ulid.Make(),
			},
			ModelParameters: []map[string]any{
				{"param1": "value1"},
			},
		}
		require.Error(t, req.Validate(), "expected request with duplicate model IDs to fail validation")
	})

	t.Run("DuplicatePromptTemplateIDs", func(t *testing.T) {
		promptID := ulid.Make()
		req := &api.CreateRunRequest{
			ModelIDs: []ulid.ULID{
				ulid.Make(),
			},
			PromptTemplateIDs: []ulid.ULID{
				promptID,
				promptID,
			},
			ModelParameters: []map[string]any{
				{"param1": "value1"},
			},
		}
		require.Error(t, req.Validate(), "expected request with duplicate prompt template IDs to fail validation")
	})

	t.Run("DuplicateModelParameters", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs: []ulid.ULID{
				ulid.Make(),
			},
			PromptTemplateIDs: []ulid.ULID{
				ulid.Make(),
			},
			ModelParameters: []map[string]any{
				{"param1": "value1", "param2": "value2"},
				{"param2": "value2", "param1": "value1"},
			},
		}
		require.Error(t, req.Validate(), "expected request with duplicate model parameters to fail validation")
	})

	t.Run("MissingModelIDs", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{},
			PromptTemplateIDs: []ulid.ULID{ulid.Make()},
			ModelParameters:   []map[string]any{{"param1": "value1"}},
		}
		require.Error(t, req.Validate(), "expected request with missing model IDs to fail validation")
	})

	t.Run("MissingPromptTemplateIDs", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{},
			ModelParameters:   []map[string]any{{"param1": "value1"}},
		}
		require.Error(t, req.Validate(), "expected request with missing prompt template IDs to fail validation")
	})

	t.Run("MultipleVariableFields", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs: []ulid.ULID{
				ulid.Make(),
				ulid.Make(),
			},
			PromptTemplateIDs: []ulid.ULID{
				ulid.Make(),
				ulid.Make(),
			},
			ModelParameters: []map[string]any{
				{"param1": "value1"},
			},
		}
		require.Error(t, req.Validate(), "should not be able to specify multiple models and prompt templates in a single run request")
	})

	t.Run("NoViableExperiment", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{ulid.Make()},
			ModelParameters:   []map[string]any{{"param1": "value1"}},
		}
		require.Error(t, req.Validate(), "should not be able to create a run without a variable parameter")
	})
}
