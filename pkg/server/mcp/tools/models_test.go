package tools_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks the MCP response includes the selected model's ID and name.
func TestListModels(t *testing.T) {
	// Arrange a model returned by the shared operation.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	// Return a single selectable model from the mock store.
	modelID := ulid.Make()
	backend.OnListModels = func(filter.ListFilter) (tidal.Cursor[*models.Model], error) {
		return mock.SliceCursor([]*models.Model{{BaseModel: tidal.BaseModel{ID: modelID}, Name: "Example model"}}), nil
	}

	// Call the MCP tool and verify its serialized result.
	arguments, err := json.Marshal(api.ModelListQuery{PageQuery: paging.PageQuery{PageSize: 5}})
	require.NoError(t, err)
	result, err := tools.ListModelsTool(st).Handler(context.Background(), arguments)

	require.NoError(t, err)
	// Verify the API-shaped MCP result.
	var out api.ModelList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Len(t, out.Models, 1)
	require.Equal(t, modelID, out.Models[0].ID)
	require.Equal(t, "Example model", out.Models[0].Name)
}
