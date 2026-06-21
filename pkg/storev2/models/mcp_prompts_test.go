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
// MCPPrompt
//=============================================================================

// TestMCPPromptCRUDConformance verifies MCPPrompt satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMCPPromptCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*MCPPrompt]{
		Table:  "mcp_prompts",
		Create: createConformanceMCPPrompt,
		Update: updateConformanceMCPPrompt,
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

//=============================================================================
// Helpers
//=============================================================================

func createConformanceMCPPrompt() *MCPPrompt {
	return &MCPPrompt{
		IntegrationID: fxIntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   "Conformance prompt description",
		Name:          "Test Prompt",
		Title:         "Test Prompt Title",
		Arguments:     &Arguments{{Name: "topic", Required: true}},
	}
}

func updateConformanceMCPPrompt(p *MCPPrompt) {
	p.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	p.Description = "Updated prompt description"
	p.Name = "Test Prompt 2"
	p.Title = "Test Prompt Title 2"
	p.Arguments = &Arguments{{Name: "updated", Required: false, Title: "Updated"}}
}
