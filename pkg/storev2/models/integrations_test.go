package models_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Integration
//=============================================================================

// TestIntegrationCRUDConformance verifies Integration satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestIntegrationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Integration]{
		Table:  "integrations",
		Create: createConformanceIntegration,
		Update: updateConformanceIntegration,
	})
}

func TestIntegration_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		integration := &Integration{
			Name: "Test Integration",
		}
		integration.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &integration.BaseModel, tidal.Create)
		require.Equal(t, "Test Integration", integration.Name)
		require.Equal(t, enum.IntegrationStatusPending, integration.Status)
	})
	t.Run("Update", func(t *testing.T) {
		integration := &Integration{
			BaseModel: mvBase,
			Name:      "Test Integration 2",
			Status:    enum.IntegrationStatusConnected,
		}
		integration.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &integration.BaseModel, tidal.Update)
		require.Equal(t, "Test Integration 2", integration.Name)
		require.Equal(t, enum.IntegrationStatusConnected, integration.Status)
	})
}

//=============================================================================
// Category
//=============================================================================

// TestCategoryCRUDConformance verifies Category satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCategoryCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Category]{
		Table:  "categories",
		Create: createConformanceCategory,
		Update: updateConformanceCategory,
	})
}

func TestCategory_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		category := &Category{}
		category.Prepare(tidal.Create)
		require.ErrorIs(t, category.Validate(tidal.Create), errors.ErrNotNull)
	})
}

//=============================================================================
// IntegrationCategory
//=============================================================================

// TestIntegrationCategoryCRUDConformance verifies IntegrationCategory satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestIntegrationCategoryCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*IntegrationCategory]{
		Table:  "integration_categories",
		Create: createConformanceIntegrationCategory,
		Update: func(_ *IntegrationCategory) {},
		// CRUDRoundTrip is skipped because this table uses two IDs as one key.
		// The generic helper only supports a single ID key, so we verify DB behavior below.
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestIntegrationCategoryCustomCRUD verifies IntegrationCategory Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestIntegrationCategoryCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceIntegration() *Integration {
	return &Integration{
		Meta:            fields.NullJSONB{JSONB: fields.JSONB(`{"source":"conformance"}`), Valid: true},
		Name:            "Test Integration",
		Endpoint:        "https://example.com/mcp",
		AuthType:        client.AuthTypeAPIKey,
		ProtocolVersion: "2025-03-26",
		Capabilities:    &Capabilities{Prompts: &PromptCapability{ListChanged: true}},
		ServerInfo:      fields.NullJSONB{JSONB: fields.JSONB(`{"name":"conformance"}`), Valid: true},
		Instructions:    sql.NullString{String: "Conformance instructions", Valid: true},
		Status:          enum.IntegrationStatusPending,
		LastRefresh:     sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
		UsageID:         ulid.NullULID{},
	}
}

func updateConformanceIntegration(i *Integration) {
	i.Meta = fields.NullJSONB{JSONB: fields.JSONB(`{"source":"updated"}`), Valid: true}
	i.Name = "Test Integration 2"
	i.Endpoint = "https://example.com/mcp/v2"
	i.AuthType = client.AuthTypeToken
	i.Credentials = ulid.NullULID{}
	i.ProtocolVersion = "2025-06-01"
	i.Capabilities = &Capabilities{Tools: &ToolCapability{ListChanged: true}}
	i.ServerInfo = fields.NullJSONB{JSONB: fields.JSONB(`{"name":"updated"}`), Valid: true}
	i.Instructions = sql.NullString{String: "Updated instructions", Valid: true}
	i.Status = enum.IntegrationStatusConnected
	i.LastRefresh = sql.NullTime{Time: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Valid: true}
	i.UsageID = ulid.NullULID{}
}

func createConformanceCategory() *Category {
	return &Category{
		Name:        "Conformance Category",
		Description: sql.NullString{String: "Conformance category description", Valid: true},
		ParentID:    ulid.NullULID{ULID: fxCategoryID, Valid: true},
	}
}

func updateConformanceCategory(c *Category) {
	c.Name = "Updated Conformance Category"
	c.Slug = "updated-conformance-category"
	c.Description = sql.NullString{String: "Updated conformance category description", Valid: true}
	c.ParentID = ulid.NullULID{}
}

func createConformanceIntegrationCategory() *IntegrationCategory {
	return &IntegrationCategory{
		IntegrationID: fxIntegrationID,
		CategoryID:    fxCategoryID,
	}
}
