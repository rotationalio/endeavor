package tools_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks the MCP list response includes the requested experiment ID and
// generations.
func TestListGenerations(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	// Return one generation associated with the requested experiment.
	experimentID, generationID := ulid.Make(), ulid.Make()
	backend.OnListGenerations = func(filter.ListFilter) (tidal.Cursor[*models.Generation], error) {
		return mock.SliceCursor([]*models.Generation{{
			BaseModel:    tidal.BaseModel{ID: generationID},
			ExperimentID: ulid.NullULID{ULID: experimentID, Valid: true},
			OutputText:   sql.NullString{String: "completed output", Valid: true},
		}}), nil
	}

	arguments, err := json.Marshal(api.GenerationListQuery{ExperimentID: experimentID})
	require.NoError(t, err)
	result, err := tools.ListGenerationsTool(st).Handler(context.Background(), arguments)
	require.NoError(t, err)

	// Verify the API-shaped MCP result.
	var out api.GenerationList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, experimentID, out.ExperimentID)
	require.Len(t, out.Generations, 1)
	require.Equal(t, generationID, out.Generations[0].ID)
	require.Equal(t, "completed output", out.Generations[0].OutputText)
}

// Checks the MCP detail response includes output and neighboring IDs.
func TestGetGeneration(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	// Return a generation and its adjacent rows from the mock store.
	generationID, previousID, nextID := ulid.Make(), ulid.Make(), ulid.Make()
	backend.OnRetrieveGeneration = func(id ulid.ULID) (*models.Generation, error) {
		require.Equal(t, generationID, id)
		return &models.Generation{
			BaseModel:  tidal.BaseModel{ID: generationID},
			OutputText: sql.NullString{String: "generation output", Valid: true},
		}, nil
	}
	backend.OnRetrievePrevNextGenerations = func(*models.Generation) (*models.Generation, *models.Generation, error) {
		return &models.Generation{BaseModel: tidal.BaseModel{ID: previousID}}, &models.Generation{BaseModel: tidal.BaseModel{ID: nextID}}, nil
	}

	arguments, err := json.Marshal(tools.GetGenerationInput{GenerationID: generationID})
	require.NoError(t, err)
	result, err := tools.GetGenerationTool(st).Handler(context.Background(), arguments)
	require.NoError(t, err)

	// Verify the API-shaped MCP result.
	var out api.Generation
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, generationID, out.ID)
	require.Equal(t, "generation output", out.OutputText)
	require.Equal(t, previousID, out.PrevID)
	require.Equal(t, nextID, out.NextID)
}
