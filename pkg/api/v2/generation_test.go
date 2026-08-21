package api_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/ulid"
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
			ExperimentID: ulid.MustParse("01KYMRNCXY7Z6WXK6EVFHWXKSF"),
		})

		raw, err := json.Marshal(out)
		require.NoError(t, err)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(raw, &payload))
		require.Contains(t, payload, "experiment_id")
		require.NotContains(t, payload, "release_id")
	})

	t.Run("ReleaseParent", func(t *testing.T) {
		out := api.NewGenerationList(nil, &api.GenerationListQuery{
			PageQuery: paging.PageQuery{PageSize: 25, Offset: 0},
			ReleaseID: ulid.MustParse("01KYMRNK1JNQNW8T9EFKJJV4BE"),
		})

		raw, err := json.Marshal(out)
		require.NoError(t, err)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(raw, &payload))
		require.Contains(t, payload, "release_id")
		require.NotContains(t, payload, "experiment_id")
	})
}

// Ensures generation usage counters are exposed in API responses while
// remaining absent from generation write inputs.
func TestGenerationUsageOutputContract(t *testing.T) {
	t.Skip("TODO: verify read-only generation usage counter fields")
}
