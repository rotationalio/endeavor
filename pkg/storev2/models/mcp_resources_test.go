package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// TODO: Add MCPResourceCRUDConformance test

func TestMCPResource_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		resource := &MCPResource{
			Name: "Test Resource",
		}
		resource.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &resource.BaseModel, tidal.Create)
		require.Equal(t, "Test Resource", resource.Name)
	})
	t.Run("Update", func(t *testing.T) {
		resource := &MCPResource{
			BaseModel: mvBase,
			Name:      "Test Resource 2",
		}
		resource.Prepare(tidal.Update)
		AssertBaseModelPrepared(t, &resource.BaseModel, tidal.Update)
		require.Equal(t, "Test Resource 2", resource.Name)
	})
}
