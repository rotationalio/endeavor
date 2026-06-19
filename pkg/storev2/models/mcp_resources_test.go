package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestMCPResourceCRUDConformance verifies MCPResource satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPResourceCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPResource]{
		Table: "mcp_resources",
		Create: func() *MCPResource {
			integration := s.insertIntegration("Test Integration")
			return &MCPResource{
				IntegrationID: integration.ID,
				Name:          "Test Resource",
				Title:         "Test Resource Title",
				MimeType:      "text/plain",
				Size:          100,
				URI:           "https://example.com/resource.txt",
			}
		},
		Update: func(r *MCPResource) {
			r.Name = "Test Resource 2"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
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
