package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewMCPTool returns an MCP tool row for conformance tests.
func NewMCPTool() *models.MCPTool {
	return &models.MCPTool{
		IntegrationID:  IntegrationID,
		Meta:           fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:    sql.NullString{String: "Conformance tool description", Valid: true},
		Name:           "Test Tool",
		Title:          "Test Tool Title",
		InputSchemaID:  ulid.NullULID{},
		OutputSchemaID: ulid.NullULID{},
		Annotations:    &models.ToolAnnotations{{Title: "create", ReadOnlyHint: true}},
	}
}

// UpdateMCPTool mutates an MCP tool row for update roundtrip tests.
func UpdateMCPTool(t *models.MCPTool) {
	t.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	t.Description = sql.NullString{String: "Updated tool description", Valid: true}
	t.Name = "Test Tool 2"
	t.Title = "Test Tool Title 2"
	t.InputSchemaID = ulid.NullULID{}
	t.OutputSchemaID = ulid.NullULID{}
	t.Annotations = &models.ToolAnnotations{{Title: "update", DestructiveHint: true}}
}
