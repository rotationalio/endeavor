package suite

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Integration
//=============================================================================

// NewIntegration returns an integration row for conformance tests.
func NewIntegration() *models.Integration {
	return &models.Integration{
		Meta:            fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Name:            "Test Integration",
		Endpoint:        sql.NullString{String: "https://example.com/mcp", Valid: true},
		AuthType:        auth.AuthTypeAPIKey,
		ProtocolVersion: sql.NullString{String: "2025-03-26", Valid: true},
		Capabilities:    &models.Capabilities{Prompts: &models.PromptCapability{ListChanged: true}},
		ServerInfo:      fields.NullJSONB{JSONB: fields.JSONB(`{"name":"conformance"}`), Valid: true},
		Instructions:    sql.NullString{String: "Conformance instructions", Valid: true},
		Status:          clienttype.StatusPending,
		LastRefresh:     fields.Time(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		UsageID:         ulid.NullULID{},
	}
}

// UpdateIntegration mutates an integration row for update roundtrip tests.
func UpdateIntegration(i *models.Integration) {
	i.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	i.Name = "Test Integration 2"
	i.Endpoint = sql.NullString{String: "https://example.com/mcp/v2", Valid: true}
	i.AuthType = auth.AuthTypeToken
	i.Credentials = ulid.NullULID{}
	i.ProtocolVersion = sql.NullString{String: "2025-06-01", Valid: true}
	i.Capabilities = &models.Capabilities{Tools: &models.ToolCapability{ListChanged: true}}
	i.ServerInfo = fields.NullJSONB{JSONB: fields.JSONB(`{"name":"updated"}`), Valid: true}
	i.Instructions = sql.NullString{String: "Updated instructions", Valid: true}
	i.Status = clienttype.StatusConnected
	i.LastRefresh = fields.Time(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	i.UsageID = ulid.NullULID{}
}

//=============================================================================
// Category
//=============================================================================

// NewCategory returns a category row for conformance tests.
func NewCategory() *models.Category {
	return &models.Category{
		Name:        "Conformance Category",
		Description: sql.NullString{String: "Conformance category description", Valid: true},
		ParentID:    ulid.NullULID{ULID: CategoryID, Valid: true},
	}
}

// UpdateCategory mutates a category row for update roundtrip tests.
func UpdateCategory(c *models.Category) {
	c.Name = "Updated Conformance Category"
	c.Slug = "updated-conformance-category"
	c.Description = sql.NullString{String: "Updated conformance category description", Valid: true}
	c.ParentID = ulid.NullULID{}
}

//=============================================================================
// IntegrationCategory
//=============================================================================

// NewIntegrationCategory returns an integration category association for conformance tests.
func NewIntegrationCategory() *models.IntegrationCategory {
	return &models.IntegrationCategory{
		IntegrationID: IntegrationID,
		CategoryID:    CategoryID,
	}
}
