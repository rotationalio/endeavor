package models_test

import (
	"bytes"
	"database/sql"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

// Also tests [models.Integration.Copy] and the MCP* capabilities DeepCopy
// functions.
func TestIntegration_DeepCopy(t *testing.T) {
	// Setup
	integration := &models.Integration{
		BaseModel: models.BaseModel{
			ID:       ulid.MakeSecure(),
			Created:  time.Now().Add(-8 * time.Hour),
			Modified: time.Now().Add(-1 * time.Hour),
		},
		Meta:            nil, // intentionally nil
		Name:            "integration",
		Endpoint:        "http://example.com/mcp",
		Category:        "category",
		ProtocolVersion: "protocol_version",
		Capabilities:    nil, // intentionally nil
		ServerInfo:      nil, // intentionally nil
		Instructions:    sql.NullString{},
		Status:          enum.IntegrationStatusPending,
		LastRefresh:     sql.NullTime{},
	}
	integration.SetTools([]*models.MCPTool{{Name: "name", Description: "desc"}})
	integration.SetResources([]*models.MCPResource{{Name: "name", Description: "desc"}})
	integration.SetPrompts([]*models.MCPPrompt{{Name: "name", Description: "desc"}})
	copy := integration.DeepCopy()

	// Test
	integCmp := compare.New(integration)
	copyCmp := compare.New(copy)
	require.Truef(t, bytes.Equal(integration.Hash().Sum(nil), copy.Hash().Sum(nil)), "integration hashes do not match expected result:\n%x\n%x", integration.Hash().Sum(nil), copy.Hash().Sum(nil))
	require.Truef(t, bytes.Equal(integCmp.ToolsHash.Sum(nil), copyCmp.ToolsHash.Sum(nil)), "tool hashes do not match expected result:\n%x\n%x", integCmp.ToolsHash.Sum(nil), copyCmp.ToolsHash.Sum(nil))
	require.Truef(t, bytes.Equal(integCmp.ResourcesHash.Sum(nil), copyCmp.ResourcesHash.Sum(nil)), "resource hashes do not match expected result:\n%x\n%x", integCmp.ResourcesHash.Sum(nil), copyCmp.ResourcesHash.Sum(nil))
	require.Truef(t, bytes.Equal(integCmp.PromptsHash.Sum(nil), copyCmp.PromptsHash.Sum(nil)), "prompt hashes do not match expected result:\n%x\n%x", integCmp.PromptsHash.Sum(nil), copyCmp.PromptsHash.Sum(nil))
	require.Truef(t, bytes.Equal(integCmp.RootHash.Sum(nil), copyCmp.RootHash.Sum(nil)), "root hashes do not match expected result:\n%x\n%x", integCmp.RootHash.Sum(nil), copyCmp.RootHash.Sum(nil))
}

// Also tests [models.Integration.UpdateFromInit].
func TestIntegration_CopyFromInit(t *testing.T) {
	// Setup
	integration := &models.Integration{
		BaseModel: models.BaseModel{
			ID:       ulid.MakeSecure(),
			Created:  time.Now().Add(-8 * time.Hour),
			Modified: time.Now().Add(-1 * time.Hour),
		},
		Meta:            nil, // intentionally nil
		Name:            "integration",
		Endpoint:        "http://example.com/mcp",
		Category:        "category",
		ProtocolVersion: "protocol_version",
		Capabilities:    nil, // intentionally nil
		ServerInfo:      nil, // intentionally nil
		Instructions:    sql.NullString{},
		Status:          enum.IntegrationStatusPending,
		LastRefresh:     sql.NullTime{},
	}
	copy, err := integration.CopyFromInit(&mcpsdk.InitializeResult{
		Meta: map[string]any{"something": 1234.5, "1234.5": "something"},
		Capabilities: &mcpsdk.ServerCapabilities{
			Completions:  &mcpsdk.CompletionCapabilities{},
			Experimental: nil,
			Logging:      &mcpsdk.LoggingCapabilities{},
			Prompts: &mcpsdk.PromptCapabilities{
				ListChanged: true,
			},
			Resources: &mcpsdk.ResourceCapabilities{
				ListChanged: false,
				Subscribe:   true,
			},
			Tools: nil, // intentionally nil
		},
		Instructions:    "instructions_" + ulid.MakeSecure().String(),
		ProtocolVersion: "test_" + ulid.MakeSecure().String(),
		ServerInfo: &mcpsdk.Implementation{
			Name:    "name_" + ulid.MakeSecure().String(),
			Title:   "title_" + ulid.MakeSecure().String(),
			Version: "vers_" + ulid.MakeSecure().String(),
		},
	})

	// Tests
	require.NoError(t, err)
	require.NotEqual(t, integration.Hash().Sum(nil), copy.Hash().Sum(nil))
}
