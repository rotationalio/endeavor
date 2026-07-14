package api_test

// Unit tests for APIv2 MCP resource types.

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
// MCP Resource Conversions
//=============================================================================

// TestMCPResourceModelRoundTrip verifies resource metadata and annotations conversion.
func TestMCPResourceModelRoundTrip(t *testing.T) {
	integrationID := ulid.Make()
	store := &models.MCPResource{
		BaseModel:     tidal.BaseModel{ID: ulid.Make()},
		IntegrationID: integrationID,
		Meta:          mustJSONB(t, map[string]any{"source": "test"}),
		Description:   nullableString("A document resource."),
		MimeType:      "text/plain",
		Name:          "document",
		Title:         "Document",
		Size:          128,
		URI:           "https://example.com/document.txt",
		Annotations: &models.ResourceAnnotations{
			&models.ResourceAnnotation{
				Audience:     []models.Role{models.Role("user"), models.Role("assistant")},
				LastModified: "2026-07-13T00:00:00Z",
				Priority:     0.75,
			},
		},
	}

	out, err := api.NewResource(store)
	require.NoError(t, err)
	require.Equal(t, integrationID, out.IntegrationID)
	require.Equal(t, "test", out.Meta["source"])
	require.Equal(t, []api.Role{api.Role("user"), api.Role("assistant")}, out.Annotations.Audience)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

//=============================================================================
// MCP Resource List Wrappers
//=============================================================================

// TestMCPResourceListWrapper verifies paginated resource list construction.
func TestMCPResourceListWrapper(t *testing.T) {
	page := paging.NewPage(&paging.PageQuery{PageSize: 5, Offset: 1})
	list, err := api.NewResourceList([]*models.MCPResource{{Name: "document"}}, page)
	require.NoError(t, err)
	require.Equal(t, page, list.Page)
	require.Len(t, list.Resources, 1)
}
