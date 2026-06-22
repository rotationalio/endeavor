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
// MCPResource
//=============================================================================

// TestMCPResourceCRUDConformance verifies MCPResource satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPResourceCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPResource]{
		Table:  "mcp_resources",
		Create: suite.NewMCPResource,
		Update: suite.UpdateMCPResource,
	})
}

func TestMCPResource_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		resource := &MCPResource{
			Name: "Test Resource",
		}
		resource.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &resource.BaseModel, tidal.Create)
		require.Equal(t, "Test Resource", resource.Name)
	})
	t.Run("Update", func(t *testing.T) {
		resource := &MCPResource{
			BaseModel: suite.MockBase,
			Name:      "Test Resource 2",
		}
		resource.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &resource.BaseModel, tidal.Update)
		require.Equal(t, "Test Resource 2", resource.Name)
	})
}
