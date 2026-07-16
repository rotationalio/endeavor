package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation Validation
//=============================================================================

// TestGenerationValidate verifies generation create/update validation rules.
func TestGenerationValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		g := &api.Generation{
			DTO:            api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			TaskVersionID:  ulid.Make(),
			Title:          "Run title",
			InputModality:  1,
			OutputModality: 1,
		}
		errtest.RequireValidationFields(t, g.Validate(http.MethodPost), "id", "created", "modified")
	})

	t.Run("create requires one parent relation", func(t *testing.T) {
		g := &api.Generation{}
		errtest.RequireValidationFields(t, g.Validate(http.MethodPost), "task_version_id")
	})
}

//=============================================================================
// Generation List Output
//=============================================================================

// TestGenerationListOmitsMissingParents verifies generation list output only includes
// the active parent filter and omits the absent parent field.
func TestGenerationListOmitsMissingParents(t *testing.T) {
	t.Run("ExperimentParent", func(t *testing.T) {
		out := api.NewGenerationList(nil, &api.GenerationListQuery{
			PageQuery:    paging.PageQuery{PageSize: 25, Offset: 0},
			ExperimentID: "01KX1234567890ABCDEFGHJKL",
		})

		raw, err := json.Marshal(out)
		require.NoError(t, err)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(raw, &payload))
		require.Contains(t, payload, "experiment_id")
		require.NotContains(t, payload, "task_version_id")
	})

	t.Run("TaskVersionParent", func(t *testing.T) {
		out := api.NewGenerationList(nil, &api.GenerationListQuery{
			PageQuery:     paging.PageQuery{PageSize: 25, Offset: 0},
			TaskVersionID: "01KX0987654321LMNOPQRSTUV",
		})

		raw, err := json.Marshal(out)
		require.NoError(t, err)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(raw, &payload))
		require.Contains(t, payload, "task_version_id")
		require.NotContains(t, payload, "experiment_id")
	})
}
