package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
)

// NewMCPPrompt returns an MCP prompt row for conformance tests.
func NewMCPPrompt() *models.MCPPrompt {
	return &models.MCPPrompt{
		IntegrationID: IntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   sql.NullString{String: "Conformance prompt description", Valid: true},
		Name:          "Test Prompt",
		Title:         "Test Prompt Title",
		Arguments:     &models.Arguments{{Name: "topic", Required: true}},
	}
}

// UpdateMCPPrompt mutates an MCP prompt row for update roundtrip tests.
func UpdateMCPPrompt(p *models.MCPPrompt) {
	p.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	p.Description = sql.NullString{String: "Updated prompt description", Valid: true}
	p.Name = "Test Prompt 2"
	p.Title = "Test Prompt Title 2"
	p.Arguments = &models.Arguments{{Name: "updated", Required: false, Title: "Updated"}}
}

// EqualMCPPrompt compares two MCP prompt rows for equality.
func EqualMCPPrompt(a, b *models.MCPPrompt) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.IntegrationID == b.IntegrationID &&
		a.Name == b.Name &&
		a.Title == b.Title &&
		EqualNullString(a.Description, b.Description) &&
		EqualNullJSONB(a.Meta, b.Meta) &&
		EqualJSONValue(a.Arguments, b.Arguments) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
