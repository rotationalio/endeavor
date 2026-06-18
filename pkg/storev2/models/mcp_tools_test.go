package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// TODO: Add MCPToolCRUDConformance test

func TestMCPTool_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		tool := &MCPTool{
			Name: "Test Tool",
		}
		tool.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &tool.BaseModel, tidal.Create)
		require.Equal(t, "Test Tool", tool.Name)
	})
	t.Run("Update", func(t *testing.T) {
		tool := &MCPTool{
			BaseModel: mvBase,
			Name:      "Test Tool 2",
		}
		tool.Prepare(tidal.Update)
		AssertBaseModelPrepared(t, &tool.BaseModel, tidal.Update)
		require.Equal(t, "Test Tool 2", tool.Name)
	})
}
