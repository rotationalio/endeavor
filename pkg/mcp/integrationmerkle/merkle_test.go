package integrationmerkle_test

import (
	"bytes"
	"database/sql"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/mcp/integrationmerkle"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func TestIntegrationMerkle(t *testing.T) {
	t.Run("Identical Minimal Integrations", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: models.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  time.Now().Add(-8 * time.Hour),
				Modified: time.Now().Add(-1 * time.Hour),
			},
			Meta:            nil,
			Name:            "integration",
			Endpoint:        "http://localhost:12345/mcp",
			Category:        "category",
			ProtocolVersion: "protocol_version",
			Capabilities:    nil,
			ServerInfo:      nil,
			Instructions:    sql.NullString{},
			Status:          enum.IntegrationStatusPending,
			LastRefresh:     sql.NullTime{},
		}
		serverInteg := storeInteg.Copy()

		// Test
		storeMerkle := integrationmerkle.New(storeInteg)
		serverMerkle := integrationmerkle.New(serverInteg)
		expectMerkle(t, storeMerkle, serverMerkle, &expectedResult{
			SameRoot:        true,
			SameIntegration: true,
			SameTools:       true,
			SameResources:   true,
			SamePrompts:     true,
			ToolOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			ResourceOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			PromptOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
		})
	})

	t.Run("Identical Minimal Integrations with Different Unhashed Data", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: models.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  time.Now().Add(-8 * time.Hour),
				Modified: time.Now().Add(-1 * time.Hour),
			},
			Meta:            nil,
			Name:            "integration",
			Endpoint:        "http://example.com/mcp",
			Category:        "category",
			ProtocolVersion: "protocol_version",
			Capabilities:    nil,
			ServerInfo:      nil,
			Instructions:    sql.NullString{},
			Status:          enum.IntegrationStatusPending,
			LastRefresh:     sql.NullTime{},
		}
		serverInteg := storeInteg.Copy()

		// Change BaseModel, Status, LastRefresh which should not affect the hash
		serverInteg.BaseModel.ID = ulid.MakeSecure()
		serverInteg.BaseModel.Created = time.Now()
		serverInteg.BaseModel.Modified = time.Now()
		serverInteg.Status = enum.IntegrationStatusDisabled
		serverInteg.LastRefresh = sql.NullTime{Valid: true, Time: time.Now()}

		// Test
		storeMerkle := integrationmerkle.New(storeInteg)
		serverMerkle := integrationmerkle.New(serverInteg)
		expectMerkle(t, storeMerkle, serverMerkle, &expectedResult{
			SameRoot:        true,
			SameIntegration: true,
			SameTools:       true,
			SameResources:   true,
			SamePrompts:     true,
			ToolOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			ResourceOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			PromptOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
		})
	})

	t.Run("Different Integrations by Minimal Initialize Result", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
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
		serverInteg, err := storeInteg.CopyFromInit(&mcpsdk.InitializeResult{
			Meta:            nil, // intentionally nil
			Capabilities:    nil, // intentionally nil
			Instructions:    "instructions_" + ulid.MakeSecure().String(),
			ProtocolVersion: "test_" + ulid.MakeSecure().String(),
			ServerInfo: &mcpsdk.Implementation{
				Name:    "name_" + ulid.MakeSecure().String(),
				Title:   "title_" + ulid.MakeSecure().String(),
				Version: "vers_" + ulid.MakeSecure().String(),
			},
		})
		require.NoError(t, err)

		// Test
		storeMerkle := integrationmerkle.New(storeInteg)
		serverMerkle := integrationmerkle.New(serverInteg)
		expectMerkle(t, storeMerkle, serverMerkle, &expectedResult{
			SameRoot:        false,
			SameIntegration: false,
			SameTools:       true,
			SameResources:   true,
			SamePrompts:     true,
			ToolOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			ResourceOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			PromptOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
		})
	})

	t.Run("Different Integrations by Full Initialize Result", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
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
		serverInteg, err := storeInteg.CopyFromInit(&mcpsdk.InitializeResult{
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
		require.NoError(t, err)

		// Test
		storeMerkle := integrationmerkle.New(storeInteg)
		serverMerkle := integrationmerkle.New(serverInteg)
		expectMerkle(t, storeMerkle, serverMerkle, &expectedResult{
			SameRoot:        false,
			SameIntegration: false,
			SameTools:       true,
			SameResources:   true,
			SamePrompts:     true,
			ToolOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			ResourceOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
			PromptOps: expectedOps{
				Create: 0,
				Update: 0,
				Delete: 0,
			},
		})
	})

	t.Run("Identical Minimal Integrations with Full Capability Ops Set Checks", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: models.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  time.Now().Add(-8 * time.Hour),
				Modified: time.Now().Add(-1 * time.Hour),
			},
			Meta:            nil,
			Name:            "integration",
			Endpoint:        "http://example.com/mcp",
			Category:        "category",
			ProtocolVersion: "protocol_version",
			Capabilities:    nil,
			ServerInfo:      nil,
			Instructions:    sql.NullString{},
			Status:          enum.IntegrationStatusPending,
			LastRefresh:     sql.NullTime{},
		}
		serverInteg := storeInteg.Copy()

		// Setup tool ops (1 of each possible comparison)
		noopTool := &models.MCPTool{Name: "noop", Description: "noop"}
		createTool := &models.MCPTool{Name: "create", Description: "create"}
		updateToolStore := &models.MCPTool{Name: "update", Description: "store"}
		updateToolServer := &models.MCPTool{Name: "update", Description: "server"}
		deleteTool := &models.MCPTool{Name: "delete", Description: "delete"}
		storeInteg.SetTools([]*models.MCPTool{noopTool, updateToolStore, deleteTool})
		serverInteg.SetTools([]*models.MCPTool{noopTool, updateToolServer, createTool})

		// Setup resource ops (1 of each possible comparison)
		noopResource := &models.MCPResource{Name: "noop", Description: "noop"}
		createResource := &models.MCPResource{Name: "create", Description: "create"}
		updateResourceStore := &models.MCPResource{Name: "update", Description: "store"}
		updateResourceServer := &models.MCPResource{Name: "update", Description: "server"}
		deleteResource := &models.MCPResource{Name: "delete", Description: "delete"}
		storeInteg.SetResources([]*models.MCPResource{noopResource, updateResourceStore, deleteResource})
		serverInteg.SetResources([]*models.MCPResource{noopResource, updateResourceServer, createResource})

		// Setup prompt ops (1 of each possible comparison)
		noopPrompt := &models.MCPPrompt{Name: "noop", Description: "noop"}
		createPrompt := &models.MCPPrompt{Name: "create", Description: "create"}
		updatePromptStore := &models.MCPPrompt{Name: "update", Description: "store"}
		updatePromptServer := &models.MCPPrompt{Name: "update", Description: "server"}
		deletePrompt := &models.MCPPrompt{Name: "delete", Description: "delete"}
		storeInteg.SetPrompts([]*models.MCPPrompt{noopPrompt, updatePromptStore, deletePrompt})
		serverInteg.SetPrompts([]*models.MCPPrompt{noopPrompt, updatePromptServer, createPrompt})

		// Test
		storeMerkle := integrationmerkle.New(storeInteg)
		serverMerkle := integrationmerkle.New(serverInteg)
		expectMerkle(t, storeMerkle, serverMerkle, &expectedResult{
			SameRoot:        false,
			SameIntegration: true,
			SameTools:       false,
			SameResources:   false,
			SamePrompts:     false,
			ToolOps: expectedOps{
				Create: 1,
				Update: 1,
				Delete: 1,
			},
			ResourceOps: expectedOps{
				Create: 1,
				Update: 1,
				Delete: 1,
			},
			PromptOps: expectedOps{
				Create: 1,
				Update: 1,
				Delete: 1,
			},
		})
	})
}

// ############################################################################
// Test Helpers
// ############################################################################

type expectedOps struct {
	Create int
	Update int
	Delete int
	None   int
}

type expectedResult struct {
	SameRoot        bool
	SameIntegration bool
	SameTools       bool
	SameResources   bool
	SamePrompts     bool

	ToolOps     expectedOps
	ResourceOps expectedOps
	PromptOps   expectedOps
}

// Compares two merkles to ensure the results are as expected.
func expectMerkle(t *testing.T, storeMerkle, serverMerkle *integrationmerkle.IntegrationMerkle, expected *expectedResult) {
	// Compare hashes
	require.Equalf(t, expected.SameIntegration, bytes.Equal(storeMerkle.IntegrationHash.Sum(nil), serverMerkle.IntegrationHash.Sum(nil)), "integration hashes do not match expected result:\n%x\n%x", storeMerkle.IntegrationHash.Sum(nil), serverMerkle.IntegrationHash.Sum(nil))
	require.Equalf(t, expected.SameTools, bytes.Equal(storeMerkle.ToolsHash.Sum(nil), serverMerkle.ToolsHash.Sum(nil)), "tool hashes do not match expected result:\n%x\n%x", storeMerkle.ToolsHash.Sum(nil), serverMerkle.ToolsHash.Sum(nil))
	require.Equalf(t, expected.SameResources, bytes.Equal(storeMerkle.ResourcesHash.Sum(nil), serverMerkle.ResourcesHash.Sum(nil)), "resource hashes do not match expected result:\n%x\n%x", storeMerkle.ResourcesHash.Sum(nil), serverMerkle.ResourcesHash.Sum(nil))
	require.Equalf(t, expected.SamePrompts, bytes.Equal(storeMerkle.PromptsHash.Sum(nil), serverMerkle.PromptsHash.Sum(nil)), "prompt hashes do not match expected result:\n%x\n%x", storeMerkle.PromptsHash.Sum(nil), serverMerkle.PromptsHash.Sum(nil))
	require.Equalf(t, expected.SameRoot, bytes.Equal(storeMerkle.RootHash.Sum(nil), serverMerkle.RootHash.Sum(nil)), "root hashes do not match expected result:\n%x\n%x", storeMerkle.RootHash.Sum(nil), serverMerkle.RootHash.Sum(nil))

	// Compare tool ops
	require.Len(t, integrationmerkle.CreateTools(storeMerkle, serverMerkle), expected.ToolOps.Create, "number of tools that would be created is incorrect")
	require.Len(t, integrationmerkle.UpdateTools(storeMerkle, serverMerkle), expected.ToolOps.Update, "number of tools that would be updated is incorrect")
	require.Len(t, integrationmerkle.DeleteTools(storeMerkle, serverMerkle), expected.ToolOps.Delete, "number of tools that would be deleted is incorrect")

	// Compare resource ops
	require.Len(t, integrationmerkle.CreateResources(storeMerkle, serverMerkle), expected.ResourceOps.Create, "number of resources that would be created is incorrect")
	require.Len(t, integrationmerkle.UpdateResources(storeMerkle, serverMerkle), expected.ResourceOps.Update, "number of resources that would be updated is incorrect")
	require.Len(t, integrationmerkle.DeleteResources(storeMerkle, serverMerkle), expected.ResourceOps.Delete, "number of resources that would be deleted is incorrect")

	// Compare prompt ops
	require.Len(t, integrationmerkle.CreatePrompts(storeMerkle, serverMerkle), expected.PromptOps.Create, "number of prompts that would be created is incorrect")
	require.Len(t, integrationmerkle.UpdatePrompts(storeMerkle, serverMerkle), expected.PromptOps.Update, "number of prompts that would be updated is incorrect")
	require.Len(t, integrationmerkle.DeletePrompts(storeMerkle, serverMerkle), expected.PromptOps.Delete, "number of prompts that would be deleted is incorrect")
}
