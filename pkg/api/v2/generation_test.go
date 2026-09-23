package api_test

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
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

// Verifies generation invocation and tool-call counters are exposed as
// read-only response fields and preserve nullability.
func TestGenerationUsageOutput(t *testing.T) {
	// Set up a persisted generation with both counters populated.
	generation := &models.Generation{
		Invocations: sql.NullInt64{Int64: 3, Valid: true},
		ToolCalls:   sql.NullInt64{Int64: 2, Valid: true},
	}

	// Convert and serialize the generation to verify response output.
	out := api.NewGeneration(generation)

	require.Equal(t, int64(3), *out.Invocations)
	require.Equal(t, int64(2), *out.ToolCalls)
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"invocations":3`)
	require.Contains(t, string(raw), `"tool_calls":2`)

	// Clear the nullable counters and verify they remain omitted.
	generation.Invocations = sql.NullInt64{}
	generation.ToolCalls = sql.NullInt64{}
	out = api.NewGeneration(generation)
	require.Nil(t, out.Invocations)
	require.Nil(t, out.ToolCalls)
}

func TestTestCaseConvertRequestValidateTaskIDs(t *testing.T) {
	require.NoError(t, (&api.TestCaseConvertRequest{
		TaskIDs: []ulid.ULID{ulid.Make()},
	}).Validate())

	require.Error(t, (&api.TestCaseConvertRequest{}).Validate())
	require.Error(t, (&api.TestCaseConvertRequest{
		TaskIDs: []ulid.ULID{ulid.ULID{}},
	}).Validate())
}
