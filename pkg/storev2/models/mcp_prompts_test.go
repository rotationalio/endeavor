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
// MCPPrompt
//=============================================================================

// TestMCPPromptCRUDConformance verifies MCPPrompt satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPPromptCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPPrompt]{
		Table:  "mcp_prompts",
		Create: suite.NewMCPPrompt,
		Update: suite.UpdateMCPPrompt,
	})
}

func TestMCPPrompt_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		prompt := &MCPPrompt{
			Name: "Test Prompt",
		}
		prompt.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &prompt.BaseModel, tidal.Create)
		require.Equal(t, "Test Prompt", prompt.Name)
	})
	t.Run("Update", func(t *testing.T) {
		prompt := &MCPPrompt{
			BaseModel: suite.MockBase,
			Name:      "Test Prompt 2",
		}
		prompt.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &prompt.BaseModel, tidal.Update)
		require.Equal(t, "Test Prompt 2", prompt.Name)
	})
}
