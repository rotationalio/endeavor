package api_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
)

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
