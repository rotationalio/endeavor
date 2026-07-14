package api_test

// Unit tests for APIv2 MCP tool types.

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCP Tool Conversions
//=============================================================================

// TestNewToolUsesLoadedSchemaAssociations verifies API conversion emits schema
// documents when the store has loaded the MCPTool associations.
func TestNewToolUsesLoadedSchemaAssociations(t *testing.T) {
	tool := &models.MCPTool{
		InputSchema: &models.Schema{
			Data: sql.NullString{String: `{"type":"object","properties":{"name":{"type":"string"}}}`, Valid: true},
		},
		OutputSchema: &models.Schema{
			Data: sql.NullString{String: `{"type":"string"}`, Valid: true},
		},
	}

	out, err := api.NewTool(tool)
	require.NoError(t, err)
	require.Equal(t, "object", out.InputSchema["type"])
	require.Equal(t, "string", out.OutputSchema["type"])
}

// TestMCPToolModelRoundTrip verifies tool metadata, schema IDs, and annotations conversion.
func TestMCPToolModelRoundTrip(t *testing.T) {
	integrationID := ulid.Make()
	inputSchemaID := ulid.Make()
	outputSchemaID := ulid.Make()
	store := &models.MCPTool{
		BaseModel:      tidal.BaseModel{ID: ulid.Make()},
		IntegrationID:  integrationID,
		Meta:           mustJSONB(t, map[string]any{"source": "test"}),
		Description:    sql.NullString{String: "Runs a task.", Valid: true},
		Name:           "run",
		Title:          "Run",
		InputSchemaID:  ulid.NullULID{ULID: inputSchemaID, Valid: true},
		OutputSchemaID: ulid.NullULID{ULID: outputSchemaID, Valid: true},
		Annotations: &models.ToolAnnotations{
			&models.ToolAnnotation{ReadOnlyHint: true, Title: "Run safely"},
		},
	}

	out, err := api.NewTool(store)
	require.NoError(t, err)
	require.Equal(t, integrationID, out.IntegrationID)
	require.Equal(t, "test", out.Meta["source"])
	require.Equal(t, inputSchemaID.String(), out.InputSchema["id"])
	require.Equal(t, outputSchemaID.String(), out.OutputSchema["id"])
	require.True(t, out.Annotations.ReadOnlyHint)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

//=============================================================================
// MCP Tool List Wrappers
//=============================================================================

// TestMCPToolListWrapper verifies paginated tool list construction.
func TestMCPToolListWrapper(t *testing.T) {
	page := paging.NewPage(&paging.PageQuery{PageSize: 5, Offset: 1})
	list, err := api.NewToolList([]*models.MCPTool{{Name: "run"}}, page)
	require.NoError(t, err)
	require.Equal(t, page, list.Page)
	require.Len(t, list.Tools, 1)
}
