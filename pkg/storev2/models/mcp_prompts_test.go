package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// TODO: Add MCPPromptCRUDConformance test

func TestMCPPrompt_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		prompt := &MCPPrompt{
			Name: "Test Prompt",
		}
		prompt.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &prompt.BaseModel, tidal.Create)
		require.Equal(t, "Test Prompt", prompt.Name)
	})
	t.Run("Update", func(t *testing.T) {
		prompt := &MCPPrompt{
			BaseModel: mvBase,
			Name:      "Test Prompt 2",
		}
		prompt.Prepare(tidal.Update)
		AssertBaseModelPrepared(t, &prompt.BaseModel, tidal.Update)
		require.Equal(t, "Test Prompt 2", prompt.Name)
	})
}
