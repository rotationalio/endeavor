package suite

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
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
		AuthType:        client.AuthTypeAPIKey,
		ProtocolVersion: sql.NullString{String: "2025-03-26", Valid: true},
		Capabilities:    &models.Capabilities{Prompts: &models.PromptCapability{ListChanged: true}},
		ServerInfo:      fields.NullJSONB{JSONB: fields.JSONB(`{"name":"conformance"}`), Valid: true},
		Instructions:    sql.NullString{String: "Conformance instructions", Valid: true},
		Status:          enum.IntegrationStatusPending,
		LastRefresh:     sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
		UsageID:         ulid.NullULID{},
	}
}

// UpdateIntegration mutates an integration row for update roundtrip tests.
func UpdateIntegration(i *models.Integration) {
	i.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	i.Name = "Test Integration 2"
	i.Endpoint = sql.NullString{String: "https://example.com/mcp/v2", Valid: true}
	i.AuthType = client.AuthTypeToken
	i.Credentials = ulid.NullULID{}
	i.ProtocolVersion = sql.NullString{String: "2025-06-01", Valid: true}
	i.Capabilities = &models.Capabilities{Tools: &models.ToolCapability{ListChanged: true}}
	i.ServerInfo = fields.NullJSONB{JSONB: fields.JSONB(`{"name":"updated"}`), Valid: true}
	i.Instructions = sql.NullString{String: "Updated instructions", Valid: true}
	i.Status = enum.IntegrationStatusConnected
	i.LastRefresh = sql.NullTime{Time: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	i.UsageID = ulid.NullULID{}
}

// EqualIntegration compares two integration rows for equality.
func EqualIntegration(a, b *models.Integration) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Endpoint == b.Endpoint &&
		a.AuthType == b.AuthType &&
		a.ProtocolVersion == b.ProtocolVersion &&
		a.Instructions == b.Instructions &&
		a.Status == b.Status &&
		EqualNullULID(a.Credentials, b.Credentials) &&
		EqualNullULID(a.UsageID, b.UsageID) &&
		EqualNullTime(a.LastRefresh, b.LastRefresh) &&
		EqualNullJSONB(a.Meta, b.Meta) &&
		EqualNullJSONB(a.ServerInfo, b.ServerInfo) &&
		equalCapabilities(a.Capabilities, b.Capabilities) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}

func equalCapabilities(a, b *models.Capabilities) bool {
	if a == nil || b == nil {
		return a == b
	}

	if !EqualNullJSONB(a.Completions, b.Completions) ||
		!EqualNullJSONB(a.Experimental, b.Experimental) ||
		!EqualNullJSONB(a.Logging, b.Logging) {
		return false
	}

	if !equalPromptCapability(a.Prompts, b.Prompts) ||
		!equalResourceCapability(a.Resources, b.Resources) ||
		!equalToolCapability(a.Tools, b.Tools) {
		return false
	}

	return true
}

func equalPromptCapability(a, b *models.PromptCapability) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ListChanged == b.ListChanged
}

func equalResourceCapability(a, b *models.ResourceCapability) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ListChanged == b.ListChanged && a.Subscribe == b.Subscribe
}

func equalToolCapability(a, b *models.ToolCapability) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ListChanged == b.ListChanged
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

// EqualCategory compares two category rows for equality.
func EqualCategory(a, b *models.Category) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Slug == b.Slug &&
		a.Description == b.Description &&
		EqualNullULID(a.ParentID, b.ParentID) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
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
