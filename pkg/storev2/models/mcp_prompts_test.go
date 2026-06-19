package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestMCPPromptCRUDConformance verifies MCPPrompt satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPPromptCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPPrompt]{
		Table: "mcp_prompts",
		Create: func() *MCPPrompt {
			integration := s.insertIntegration("Test Integration")
			return &MCPPrompt{
				IntegrationID: integration.ID,
				Name:          "Test Prompt",
				Title:         "Test Prompt Title",
			}
		},
		Update: func(p *MCPPrompt) {
			p.Name = "Test Prompt 2"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
	})
}

func TestMCPPrompt_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		prompt := &MCPPrompt{
			Name: "Test Prompt",
		}
		prompt.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &prompt.BaseModel, tidal.Create)
		require.Equal(t, "Test Prompt", prompt.Name)
	})
	t.Run("Update", func(t *testing.T) {
		prompt := &MCPPrompt{
			BaseModel: mvBase,
			Name:      "Test Prompt 2",
		}
		prompt.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &prompt.BaseModel, tidal.Update)
		require.Equal(t, "Test Prompt 2", prompt.Name)
	})
}
