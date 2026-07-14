package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// MCPTool
//=============================================================================

// TestMCPToolCRUDConformance verifies MCPTool satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPToolCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPTool]{
		Table:  "mcp_tools",
		Create: suite.NewMCPTool,
		Update: suite.UpdateMCPTool,
	})
}

func TestMCPTool_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		tool := &MCPTool{
			Name: "Test Tool",
		}
		tool.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &tool.BaseModel, tidal.Create)
		require.Equal(t, "Test Tool", tool.Name)
	})
	t.Run("Update", func(t *testing.T) {
		tool := &MCPTool{
			BaseModel: suite.MockBase,
			Name:      "Test Tool 2",
		}
		tool.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &tool.BaseModel, tidal.Update)
		require.Equal(t, "Test Tool 2", tool.Name)
	})
}

// TestMCPToolAssociationsAreNotPersisted verifies association pointers do not
// affect MCPTool persistence comparisons or hashes.
func TestMCPToolAssociationsAreNotPersisted(t *testing.T) {
	left := &MCPTool{Name: "Tool"}
	right := left.DeepCopy()
	left.InputSchema = &Schema{Name: "Input"}
	left.OutputSchema = &Schema{Name: "Output"}
	left.Integration = &Integration{Name: "Integration"}

	require.True(t, left.Equal(right))
	require.Equal(t, left.HashDataBytes(), right.HashDataBytes())
	require.Equal(t, right.Fields(tidal.Create), left.Fields(tidal.Create))
}
