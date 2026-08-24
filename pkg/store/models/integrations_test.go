package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Integration
//=============================================================================

// TestIntegrationCRUDConformance verifies Integration satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestIntegrationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Integration]{
		Table:  "integrations",
		Create: suite.NewIntegration,
		Update: suite.UpdateIntegration,
	})
}

func TestIntegration_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		integration := &Integration{
			Name: "Test Integration",
		}
		integration.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &integration.BaseModel, tidal.Create)
		require.Equal(t, "Test Integration", integration.Name)
		require.Equal(t, types.StatusPending, integration.Status)
	})
	t.Run("Update", func(t *testing.T) {
		integration := &Integration{
			BaseModel: suite.MockBase,
			Name:      "Test Integration 2",
			Status:    types.StatusConnected,
		}
		integration.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &integration.BaseModel, tidal.Update)
		require.Equal(t, "Test Integration 2", integration.Name)
		require.Equal(t, types.StatusConnected, integration.Status)
	})
}

// A fresh discovery snapshot replaces protocol-owned fields while leaving
// connection configuration untouched.
func TestIntegration_UpdateFromDiscoveryReplacesProtocolSnapshot(t *testing.T) {
	// Set up a configured integration containing stale server metadata.
	integration := &Integration{
		Endpoint: sql.NullString{String: "https://mcp.example.com", Valid: true},
		AuthType: auth.TypeOAuth2Client,
		Meta: fields.NullJSONB{
			Valid: true,
			JSONB: fields.JSONB(`{"stale":true}`),
		},
		ServerInfo: fields.NullJSONB{
			Valid: true,
			JSONB: fields.JSONB(`{"name":"old-server"}`),
		},
		Capabilities: &Capabilities{
			Tools: &ToolCapability{ListChanged: true},
		},
	}

	// Apply one complete discovery response.
	err := integration.UpdateFromDiscovery(&MCPDiscovery{
		ProtocolVersion: "2026-07-28",
		Metadata:        map[string]any{"source": "server"},
		ServerInfo:      map[string]any{"name": "new-server"},
		Capabilities: &MCPServerCapabilities{
			Resources: &ResourceCapability{Subscribe: true},
		},
		Instructions: "Use the new server.",
	})
	require.NoError(t, err)

	// Assert that refreshed protocol fields replace stale values and configuration survives.
	require.Equal(t, "https://mcp.example.com", integration.Endpoint.String)
	require.Equal(t, auth.TypeOAuth2Client, integration.AuthType)
	require.Equal(t, "2026-07-28", integration.ProtocolVersion.String)
	require.Equal(t, "Use the new server.", integration.Instructions.String)
	require.JSONEq(t, `{"source":"server"}`, string(integration.Meta.JSONB))
	require.JSONEq(t, `{"name":"new-server"}`, string(integration.ServerInfo.JSONB))
	require.Nil(t, integration.Capabilities.Tools)
	require.NotNil(t, integration.Capabilities.Resources)
	require.True(t, integration.Capabilities.Resources.Subscribe)
	require.False(t, integration.LastRefresh.IsZero())

	// Apply a server response that removes all optional protocol fields.
	err = integration.UpdateFromDiscovery(&MCPDiscovery{ProtocolVersion: "2026-07-28"})
	require.NoError(t, err)

	// Assert that removed optional values do not remain stale in the record.
	require.False(t, integration.Meta.Valid)
	require.Nil(t, integration.Capabilities)
	require.False(t, integration.ServerInfo.Valid)
	require.Equal(t, "https://mcp.example.com", integration.Endpoint.String)
	require.Equal(t, auth.TypeOAuth2Client, integration.AuthType)
}

//=============================================================================
// Category
//=============================================================================

// TestCategoryCRUDConformance verifies Category satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCategoryCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Category]{
		Table:  "categories",
		Create: suite.NewCategory,
		Update: suite.UpdateCategory,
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
		Create: suite.NewIntegrationCategory,
		Update: func(_ *IntegrationCategory) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is integration_id + category_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}
