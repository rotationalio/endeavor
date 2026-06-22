package suite

import (
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewMCPTool returns an MCP tool row for conformance tests.
func NewMCPTool() *models.MCPTool {
	return &models.MCPTool{
		IntegrationID: IntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   "Conformance tool description",
		Name:          "Test Tool",
		Title:         "Test Tool Title",
		InputSchema:   ulid.NullULID{},
		OutputSchema:  ulid.NullULID{},
		Annotations:   &models.ToolAnnotations{{Title: "create", ReadOnlyHint: true}},
	}
}

// UpdateMCPTool mutates an MCP tool row for update roundtrip tests.
func UpdateMCPTool(t *models.MCPTool) {
	t.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	t.Description = "Updated tool description"
	t.Name = "Test Tool 2"
	t.Title = "Test Tool Title 2"
	t.InputSchema = ulid.NullULID{}
	t.OutputSchema = ulid.NullULID{}
	t.Annotations = &models.ToolAnnotations{{Title: "update", DestructiveHint: true}}
}
