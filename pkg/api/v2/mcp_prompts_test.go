package api_test

// Unit tests for APIv2 MCP prompt types.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCP Prompt Conversions
//=============================================================================

// TestMCPPromptModelRoundTrip verifies prompt metadata and arguments conversion.
func TestMCPPromptModelRoundTrip(t *testing.T) {
	integrationID := ulid.Make()
	store := &models.MCPPrompt{
		BaseModel:     tidal.BaseModel{ID: ulid.Make()},
		IntegrationID: integrationID,
		Meta:          mustJSONB(t, map[string]any{"source": "test"}),
		Name:          "summarize",
		Title:         "Summarize",
		Description:   nullableString("Summarizes text."),
		Arguments: &models.Arguments{
			&models.Argument{Name: "text", Description: "Text to summarize.", Required: true},
			&models.Argument{Name: "style", Title: "Style"},
		},
	}

	out, err := api.NewPrompt(store)
	require.NoError(t, err)
	require.Equal(t, integrationID, out.IntegrationID)
	require.Equal(t, "test", out.Meta["source"])
	require.Len(t, out.Arguments, 2)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

//=============================================================================
// MCP Prompt List Wrappers
//=============================================================================

// TestMCPPromptListWrapper verifies paginated prompt list construction.
func TestMCPPromptListWrapper(t *testing.T) {
	page := paging.NewPage(&paging.PageQuery{PageSize: 5, Offset: 1})
	list, err := api.NewPromptList([]*models.MCPPrompt{{Name: "summarize"}}, page)
	require.NoError(t, err)
	require.Equal(t, page, list.Page)
	require.Len(t, list.Prompts, 1)
}
