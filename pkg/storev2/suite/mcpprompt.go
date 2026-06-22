package suite

import (
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
)

// NewMCPPrompt returns an MCP prompt row for conformance tests.
func NewMCPPrompt() *models.MCPPrompt {
	return &models.MCPPrompt{
		IntegrationID: IntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   "Conformance prompt description",
		Name:          "Test Prompt",
		Title:         "Test Prompt Title",
		Arguments:     &models.Arguments{{Name: "topic", Required: true}},
	}
}

// UpdateMCPPrompt mutates an MCP prompt row for update roundtrip tests.
func UpdateMCPPrompt(p *models.MCPPrompt) {
	p.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	p.Description = "Updated prompt description"
	p.Name = "Test Prompt 2"
	p.Title = "Test Prompt Title 2"
	p.Arguments = &models.Arguments{{Name: "updated", Required: false, Title: "Updated"}}
}
