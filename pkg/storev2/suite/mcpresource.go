package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
)

// NewMCPResource returns an MCP resource row for conformance tests.
func NewMCPResource() *models.MCPResource {
	return &models.MCPResource{
		IntegrationID: IntegrationID,
		Meta:          fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Description:   sql.NullString{String: "Conformance resource description", Valid: true},
		MimeType:      "text/plain",
		Name:          "Test Resource",
		Title:         "Test Resource Title",
		Size:          100,
		URI:           "https://example.com/resource.txt",
		Annotations:   &models.ResourceAnnotations{{Priority: 1, LastModified: "2026-01-01"}},
	}
}

// UpdateMCPResource mutates an MCP resource row for update roundtrip tests.
func UpdateMCPResource(r *models.MCPResource) {
	r.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	r.Description = sql.NullString{String: "Updated resource description", Valid: true}
	r.MimeType = "application/json"
	r.Name = "Test Resource 2"
	r.Title = "Test Resource Title 2"
	r.Size = 200
	r.URI = "https://example.com/resource-v2.json"
	r.Annotations = &models.ResourceAnnotations{{Priority: 2, LastModified: "2026-02-01"}}
}
