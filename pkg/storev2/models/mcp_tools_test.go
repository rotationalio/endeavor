package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCPTool
//=============================================================================

// TestMCPToolCRUDConformance verifies MCPTool satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPToolCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPTool]{
		Table:  "mcp_tools",
		Create: createConformanceMCPTool,
		Update: updateConformanceMCPTool,
	})
}

func TestMCPTool_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		tool := &MCPTool{
			Name: "Test Tool",
		}
		tool.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &tool.BaseModel, tidal.Create)
		require.Equal(t, "Test Tool", tool.Name)
	})
	t.Run("Update", func(t *testing.T) {
		tool := &MCPTool{
			BaseModel: mvBase,
			Name:      "Test Tool 2",
		}
		tool.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &tool.BaseModel, tidal.Update)
		require.Equal(t, "Test Tool 2", tool.Name)
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceMCPTool() *MCPTool {
	return &MCPTool{
		IntegrationID: fxIntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   "Conformance tool description",
		Name:          "Test Tool",
		Title:         "Test Tool Title",
		InputSchema:   ulid.NullULID{},
		OutputSchema:  ulid.NullULID{},
		Annotations:   &ToolAnnotations{{Title: "create", ReadOnlyHint: true}},
	}
}

func updateConformanceMCPTool(t *MCPTool) {
	t.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	t.Description = "Updated tool description"
	t.Name = "Test Tool 2"
	t.Title = "Test Tool Title 2"
	t.InputSchema = ulid.NullULID{}
	t.OutputSchema = ulid.NullULID{}
	t.Annotations = &ToolAnnotations{{Title: "update", DestructiveHint: true}}
}
