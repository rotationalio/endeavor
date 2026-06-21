package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// MCPResource
//=============================================================================

// TestMCPResourceCRUDConformance verifies MCPResource satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPResourceCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPResource]{
		Table:  "mcp_resources",
		Create: createConformanceMCPResource,
		Update: updateConformanceMCPResource,
	})
}

func TestMCPResource_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		resource := &MCPResource{
			Name: "Test Resource",
		}
		resource.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &resource.BaseModel, tidal.Create)
		require.Equal(t, "Test Resource", resource.Name)
	})
	t.Run("Update", func(t *testing.T) {
		resource := &MCPResource{
			BaseModel: mvBase,
			Name:      "Test Resource 2",
		}
		resource.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &resource.BaseModel, tidal.Update)
		require.Equal(t, "Test Resource 2", resource.Name)
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceMCPResource() *MCPResource {
	return &MCPResource{
		IntegrationID: fxIntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   "Conformance resource description",
		MimeType:      "text/plain",
		Name:          "Test Resource",
		Title:         "Test Resource Title",
		Size:          100,
		URI:           "https://example.com/resource.txt",
		Annotations:   &ResourceAnnotations{{Priority: 1, LastModified: "2026-01-01"}},
	}
}

func updateConformanceMCPResource(r *MCPResource) {
	r.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	r.Description = "Updated resource description"
	r.MimeType = "application/json"
	r.Name = "Test Resource 2"
	r.Title = "Test Resource Title 2"
	r.Size = 200
	r.URI = "https://example.com/resource-v2.json"
	r.Annotations = &ResourceAnnotations{{Priority: 2, LastModified: "2026-02-01"}}
}
