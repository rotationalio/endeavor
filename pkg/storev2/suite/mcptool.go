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
		IntegrationID: IntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   sql.NullString{String: "Conformance tool description", Valid: true},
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
	t.Description = sql.NullString{String: "Updated tool description", Valid: true}
	t.Name = "Test Tool 2"
	t.Title = "Test Tool Title 2"
	t.InputSchema = ulid.NullULID{}
	t.OutputSchema = ulid.NullULID{}
	t.Annotations = &models.ToolAnnotations{{Title: "update", DestructiveHint: true}}
}

// EqualMCPTool compares two MCP tool rows for equality.
func EqualMCPTool(a, b *models.MCPTool) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.IntegrationID == b.IntegrationID &&
		EqualNullString(a.Description, b.Description) &&
		a.Name == b.Name &&
		a.Title == b.Title &&
		EqualNullULID(a.InputSchema, b.InputSchema) &&
		EqualNullULID(a.OutputSchema, b.OutputSchema) &&
		EqualNullJSONB(a.Meta, b.Meta) &&
		EqualJSONValue(a.Annotations, b.Annotations) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
