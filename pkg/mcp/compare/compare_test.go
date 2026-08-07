package compare_test

import (
	"bytes"
	"database/sql"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// TestIntegrationCompare verifies integration hashing and create/update/delete
// detection for tools, resources, and prompts, including capability ordering
// and initialization-data changes that should not affect persisted hashes.
func TestIntegrationCompare(t *testing.T) {
	t.Run("Identical Minimal Integrations", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: tidal.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  fields.Time(time.Now().Add(-8 * time.Hour)),
				Modified: fields.Time(time.Now().Add(-1 * time.Hour)),
			},
			Name:            "integration",
			Endpoint:        sql.NullString{String: "http://localhost:12345/mcp", Valid: true},
			ProtocolVersion: sql.NullString{String: "protocol_version", Valid: true},
			Capabilities:    nil,
			Instructions:    sql.NullString{},
			Status:          types.StatusPending,
			LastRefresh:     fields.Timestamp{},
		}
		serverInteg := storeInteg.Copy()

		// Test
		storeCmp := compare.New(storeInteg, nil, nil, nil, nil, nil)
		serverCmp := compare.New(serverInteg, nil, nil, nil, nil, nil)
		expectIntegrationCompare(t, storeCmp, serverCmp, &expectedResult{
			Tools:         expectedCapabilityResult{Same: true},
			Resources:     expectedCapabilityResult{Same: true},
			Prompts:       expectedCapabilityResult{Same: true},
			InputSchemas:  expectedCapabilityResult{Same: true},
			OutputSchemas: expectedCapabilityResult{Same: true},
		})
	})

	t.Run("Identical Minimal Integrations with Different Unhashed Data", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: tidal.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  fields.Time(time.Now().Add(-8 * time.Hour)),
				Modified: fields.Time(time.Now().Add(-1 * time.Hour)),
			},
			Name:            "integration",
			Endpoint:        sql.NullString{String: "http://example.com/mcp", Valid: true},
			ProtocolVersion: sql.NullString{String: "protocol_version", Valid: true},
			Capabilities:    nil,
			Instructions:    sql.NullString{},
			Status:          types.StatusPending,
			LastRefresh:     fields.Timestamp{},
		}
		serverInteg := storeInteg.Copy()

		// Change BaseModel, Status, LastRefresh which should not affect the hash
		serverInteg.BaseModel.ID = ulid.MakeSecure()
		serverInteg.BaseModel.Created = fields.Time(time.Now())
		serverInteg.BaseModel.Modified = fields.Time(time.Now())
		serverInteg.Status = types.StatusDisabled
		serverInteg.LastRefresh = fields.Time(time.Now())

		// Test
		storeCmp := compare.New(storeInteg, nil, nil, nil, nil, nil)
		serverCmp := compare.New(serverInteg, nil, nil, nil, nil, nil)
		expectIntegrationCompare(t, storeCmp, serverCmp, &expectedResult{
			Tools:         expectedCapabilityResult{Same: true},
			Resources:     expectedCapabilityResult{Same: true},
			Prompts:       expectedCapabilityResult{Same: true},
			InputSchemas:  expectedCapabilityResult{Same: true},
			OutputSchemas: expectedCapabilityResult{Same: true},
		})
	})

	t.Run("Different Integrations by Minimal Initialize Result", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: tidal.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  fields.Time(time.Now().Add(-8 * time.Hour)),
				Modified: fields.Time(time.Now().Add(-1 * time.Hour)),
			},
			Name:            "integration",
			Endpoint:        sql.NullString{String: "http://example.com/mcp", Valid: true},
			ProtocolVersion: sql.NullString{String: "protocol_version", Valid: true},
			Capabilities:    nil, // intentionally nil
			Instructions:    sql.NullString{},
			Status:          types.StatusPending,
			LastRefresh:     fields.Timestamp{},
		}
		serverInteg, err := storeInteg.CopyFromInit(&mcpsdk.InitializeResult{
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
		storeCmp := compare.New(storeInteg, nil, nil, nil, nil, nil)
		serverCmp := compare.New(serverInteg, nil, nil, nil, nil, nil)
		expectIntegrationCompare(t, storeCmp, serverCmp, &expectedResult{
			Tools:         expectedCapabilityResult{Same: true},
			Resources:     expectedCapabilityResult{Same: true},
			Prompts:       expectedCapabilityResult{Same: true},
			InputSchemas:  expectedCapabilityResult{Same: true},
			OutputSchemas: expectedCapabilityResult{Same: true},
		})
	})

	t.Run("Different Integrations by Full Initialize Result", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: tidal.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  fields.Time(time.Now().Add(-8 * time.Hour)),
				Modified: fields.Time(time.Now().Add(-1 * time.Hour)),
			},
			Name:            "integration",
			Endpoint:        sql.NullString{String: "http://example.com/mcp", Valid: true},
			ProtocolVersion: sql.NullString{String: "protocol_version", Valid: true},
			Capabilities:    nil, // intentionally nil
			Instructions:    sql.NullString{},
			Status:          types.StatusPending,
			LastRefresh:     fields.Timestamp{},
		}
		serverInteg, err := storeInteg.CopyFromInit(&mcpsdk.InitializeResult{
			Meta: map[string]any{"something": 1234.5, "1234.5": "something"},
			Capabilities: &mcpsdk.ServerCapabilities{
				Completions:  &mcpsdk.CompletionCapabilities{},
				Experimental: nil,
				//lint:ignore SA1019 Keep logging support during MCP deprecation window
				Logging: &mcpsdk.LoggingCapabilities{},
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
		storeCmp := compare.New(storeInteg, nil, nil, nil, nil, nil)
		serverCmp := compare.New(serverInteg, nil, nil, nil, nil, nil)
		expectIntegrationCompare(t, storeCmp, serverCmp, &expectedResult{
			Tools:         expectedCapabilityResult{Same: true},
			Resources:     expectedCapabilityResult{Same: true},
			Prompts:       expectedCapabilityResult{Same: true},
			InputSchemas:  expectedCapabilityResult{Same: true},
			OutputSchemas: expectedCapabilityResult{Same: true},
		})
	})

	t.Run("Identical Minimal Integrations with Full Capability Ops Set Checks", func(t *testing.T) {
		// Setup
		storeInteg := &models.Integration{
			BaseModel: tidal.BaseModel{
				ID:       ulid.MakeSecure(),
				Created:  fields.Time(time.Now().Add(-8 * time.Hour)),
				Modified: fields.Time(time.Now().Add(-1 * time.Hour)),
			},
			Name:            "integration",
			Endpoint:        sql.NullString{String: "http://example.com/mcp", Valid: true},
			ProtocolVersion: sql.NullString{String: "protocol_version", Valid: true},
			Capabilities:    nil,
			Instructions:    sql.NullString{},
			Status:          types.StatusPending,
			LastRefresh:     fields.Timestamp{},
		}
		serverInteg := storeInteg.Copy()

		// Setup tool ops (1 of each possible comparison). The update tool has
		// identical tool data so its update is caused only by schema changes.
		noopTool := &models.MCPTool{Name: "noop", Description: sql.NullString{String: "noop", Valid: true}}
		createTool := &models.MCPTool{Name: "create", Description: sql.NullString{String: "create", Valid: true}}
		updateToolStore := &models.MCPTool{Name: "update", Description: sql.NullString{String: "update", Valid: true}}
		updateToolServer := &models.MCPTool{Name: "update", Description: sql.NullString{String: "update", Valid: true}}
		deleteTool := &models.MCPTool{Name: "delete", Description: sql.NullString{String: "delete", Valid: true}}
		schemaOnlyTool := &models.MCPTool{Name: "schema-only", Description: sql.NullString{String: "same", Valid: true}}
		storeTools := []*models.MCPTool{noopTool, updateToolStore, deleteTool, schemaOnlyTool}
		serverTools := []*models.MCPTool{noopTool, updateToolServer, createTool, schemaOnlyTool.DeepCopy()}

		// Setup input and output schema ops (1 of each possible comparison).
		storeInputSchemas := []*compare.ToolSchemaData{
			toolSchema("noop", "input", `{"type":"object"}`),
			toolSchema("update", "input", `{"type":"string"}`),
			toolSchema("delete", "input", `{"type":"number"}`),
			toolSchema("schema-only", "input", `{"type":"string"}`),
		}
		serverInputSchemas := []*compare.ToolSchemaData{
			toolSchema("noop", "input", `{"type":"object"}`),
			toolSchema("update", "input", `{"type":"boolean"}`),
			toolSchema("create", "input", `{"type":"array"}`),
			toolSchema("schema-only", "input", `{"type":"number"}`),
		}
		storeOutputSchemas := []*compare.ToolSchemaData{
			toolSchema("noop", "output", `{"type":"object"}`),
			toolSchema("update", "output", `{"type":"string"}`),
			toolSchema("delete", "output", `{"type":"number"}`),
			toolSchema("schema-only", "output", `{"type":"string"}`),
		}
		serverOutputSchemas := []*compare.ToolSchemaData{
			toolSchema("noop", "output", `{"type":"object"}`),
			toolSchema("update", "output", `{"type":"boolean"}`),
			toolSchema("create", "output", `{"type":"array"}`),
			toolSchema("schema-only", "output", `{"type":"string"}`),
		}

		// Setup resource ops (1 of each possible comparison)
		noopResource := &models.MCPResource{Name: "noop", Description: sql.NullString{String: "noop", Valid: true}}
		createResource := &models.MCPResource{Name: "create", Description: sql.NullString{String: "create", Valid: true}}
		updateResourceStore := &models.MCPResource{Name: "update", Description: sql.NullString{String: "store", Valid: true}}
		updateResourceServer := &models.MCPResource{Name: "update", Description: sql.NullString{String: "server", Valid: true}}
		deleteResource := &models.MCPResource{Name: "delete", Description: sql.NullString{String: "delete", Valid: true}}
		storeResources := []*models.MCPResource{noopResource, updateResourceStore, deleteResource}
		serverResources := []*models.MCPResource{noopResource, updateResourceServer, createResource}

		// Setup prompt ops (1 of each possible comparison)
		noopPrompt := &models.MCPPrompt{Name: "noop", Description: sql.NullString{String: "noop", Valid: true}}
		createPrompt := &models.MCPPrompt{Name: "create", Description: sql.NullString{String: "create", Valid: true}}
		updatePromptStore := &models.MCPPrompt{Name: "update", Description: sql.NullString{String: "store", Valid: true}}
		updatePromptServer := &models.MCPPrompt{Name: "update", Description: sql.NullString{String: "server", Valid: true}}
		deletePrompt := &models.MCPPrompt{Name: "delete", Description: sql.NullString{String: "delete", Valid: true}}
		storePrompts := []*models.MCPPrompt{noopPrompt, updatePromptStore, deletePrompt}
		serverPrompts := []*models.MCPPrompt{noopPrompt, updatePromptServer, createPrompt}

		// Test
		storeCmp := compare.New(storeInteg, storeTools, storeResources, storePrompts, storeInputSchemas, storeOutputSchemas)
		serverCmp := compare.New(serverInteg, serverTools, serverResources, serverPrompts, serverInputSchemas, serverOutputSchemas)
		expectIntegrationCompare(t, storeCmp, serverCmp, &expectedResult{
			Tools:         expectedCapabilityResult{Same: false, Ops: expectedOps{Create: 1, Update: 2, Delete: 1}},
			Resources:     expectedCapabilityResult{Same: false, Ops: expectedOps{Create: 1, Update: 1, Delete: 1}},
			Prompts:       expectedCapabilityResult{Same: false, Ops: expectedOps{Create: 1, Update: 1, Delete: 1}},
			InputSchemas:  expectedCapabilityResult{Same: false, Ops: expectedOps{Create: 1, Update: 2, Delete: 1}},
			OutputSchemas: expectedCapabilityResult{Same: false, Ops: expectedOps{Create: 1, Update: 1, Delete: 1}},
		})

		// A schema-only change must still update the corresponding tool.
		toolUpdates := compare.UpdateTools(storeCmp, serverCmp)
		require.Len(t, toolUpdates, 2)
		require.Contains(t, toolNames(toolUpdates), "schema-only")
	})

	t.Run("Same capabilities different slice order", func(t *testing.T) {
		toolA := &models.MCPTool{Name: "alpha", Description: sql.NullString{String: "a", Valid: true}}
		toolB := &models.MCPTool{Name: "bravo", Description: sql.NullString{String: "b", Valid: true}}
		toolC := &models.MCPTool{Name: "charlie", Description: sql.NullString{String: "c", Valid: true}}

		resA := &models.MCPResource{Name: "r1", Description: sql.NullString{String: "x", Valid: true}}
		resB := &models.MCPResource{Name: "r2", Description: sql.NullString{String: "y", Valid: true}}

		prA := &models.MCPPrompt{Name: "p1", Description: sql.NullString{String: "m", Valid: true}}
		prB := &models.MCPPrompt{Name: "p2", Description: sql.NullString{String: "n", Valid: true}}

		storeInteg := &models.Integration{Name: "i"}
		storeTools := []*models.MCPTool{toolA, toolB, toolC}
		storeResources := []*models.MCPResource{resA, resB}
		storePrompts := []*models.MCPPrompt{prA, prB}
		storeInputSchemas := []*compare.ToolSchemaData{
			toolSchema("alpha", "input", `{"type":"string"}`),
			toolSchema("bravo", "input", `{"type":"number"}`),
		}
		storeOutputSchemas := []*compare.ToolSchemaData{
			toolSchema("alpha", "output", `{"type":"boolean"}`),
			toolSchema("bravo", "output", `{"type":"array"}`),
		}

		serverInteg := &models.Integration{Name: "i"}
		serverTools := []*models.MCPTool{toolC, toolA, toolB}
		serverResources := []*models.MCPResource{resB, resA}
		serverPrompts := []*models.MCPPrompt{prB, prA}
		serverInputSchemas := []*compare.ToolSchemaData{
			storeInputSchemas[1],
			storeInputSchemas[0],
		}
		serverOutputSchemas := []*compare.ToolSchemaData{
			storeOutputSchemas[1],
			storeOutputSchemas[0],
		}

		storeCmp := compare.New(storeInteg, storeTools, storeResources, storePrompts, storeInputSchemas, storeOutputSchemas)
		serverCmp := compare.New(serverInteg, serverTools, serverResources, serverPrompts, serverInputSchemas, serverOutputSchemas)
		expectIntegrationCompare(t, storeCmp, serverCmp, &expectedResult{
			Tools:         expectedCapabilityResult{Same: true},
			Resources:     expectedCapabilityResult{Same: true},
			Prompts:       expectedCapabilityResult{Same: true},
			InputSchemas:  expectedCapabilityResult{Same: true},
			OutputSchemas: expectedCapabilityResult{Same: true},
		})
	})
}

// TestToolHashIgnoresSchemaReferences verifies that storage-specific schema
// foreign keys do not change the logical MCP tool hash.
func TestToolHashIgnoresSchemaReferences(t *testing.T) {
	first := &models.MCPTool{
		Name:           "tool",
		Description:    sql.NullString{String: "description", Valid: true},
		InputSchemaID:  ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
		OutputSchemaID: ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
	}
	second := first.DeepCopy()
	second.InputSchemaID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
	second.OutputSchemaID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}

	require.Equal(t, first.HashDataBytes(), second.HashDataBytes())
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

type expectedCapabilityResult struct {
	Same bool
	Ops  expectedOps
}

type expectedResult struct {
	Tools         expectedCapabilityResult
	Resources     expectedCapabilityResult
	Prompts       expectedCapabilityResult
	InputSchemas  expectedCapabilityResult
	OutputSchemas expectedCapabilityResult
}

// Compares two integrations to ensure the results are as expected.
func expectIntegrationCompare(t *testing.T, storeCmp, serverCmp *compare.IntegrationCompare, expected *expectedResult) {
	// Compare hashes
	require.Equalf(t, expected.Tools.Same, bytes.Equal(storeCmp.ToolsHash.Sum(nil), serverCmp.ToolsHash.Sum(nil)), "tool hashes do not match expected result:\n%x\n%x", storeCmp.ToolsHash.Sum(nil), serverCmp.ToolsHash.Sum(nil))
	require.Equalf(t, expected.Resources.Same, bytes.Equal(storeCmp.ResourcesHash.Sum(nil), serverCmp.ResourcesHash.Sum(nil)), "resource hashes do not match expected result:\n%x\n%x", storeCmp.ResourcesHash.Sum(nil), serverCmp.ResourcesHash.Sum(nil))
	require.Equalf(t, expected.Prompts.Same, bytes.Equal(storeCmp.PromptsHash.Sum(nil), serverCmp.PromptsHash.Sum(nil)), "prompt hashes do not match expected result:\n%x\n%x", storeCmp.PromptsHash.Sum(nil), serverCmp.PromptsHash.Sum(nil))
	sameRoot := expected.Tools.Same && expected.Resources.Same && expected.Prompts.Same &&
		expected.InputSchemas.Same && expected.OutputSchemas.Same
	require.Equalf(t, sameRoot, bytes.Equal(storeCmp.RootHash.Sum(nil), serverCmp.RootHash.Sum(nil)), "root hashes do not match expected result:\n%x\n%x", storeCmp.RootHash.Sum(nil), serverCmp.RootHash.Sum(nil))

	// Compare tool ops
	require.Len(t, compare.CreateTools(storeCmp, serverCmp), expected.Tools.Ops.Create, "number of tools that would be created is incorrect")
	require.Len(t, compare.UpdateTools(storeCmp, serverCmp), expected.Tools.Ops.Update, "number of tools that would be updated is incorrect")
	require.Len(t, compare.DeleteTools(storeCmp, serverCmp), expected.Tools.Ops.Delete, "number of tools that would be deleted is incorrect")

	// Compare resource ops
	require.Len(t, compare.CreateResources(storeCmp, serverCmp), expected.Resources.Ops.Create, "number of resources that would be created is incorrect")
	require.Len(t, compare.UpdateResources(storeCmp, serverCmp), expected.Resources.Ops.Update, "number of resources that would be updated is incorrect")
	require.Len(t, compare.DeleteResources(storeCmp, serverCmp), expected.Resources.Ops.Delete, "number of resources that would be deleted is incorrect")

	// Compare prompt ops
	require.Len(t, compare.CreatePrompts(storeCmp, serverCmp), expected.Prompts.Ops.Create, "number of prompts that would be created is incorrect")
	require.Len(t, compare.UpdatePrompts(storeCmp, serverCmp), expected.Prompts.Ops.Update, "number of prompts that would be updated is incorrect")
	require.Len(t, compare.DeletePrompts(storeCmp, serverCmp), expected.Prompts.Ops.Delete, "number of prompts that would be deleted is incorrect")

	// Compare input schema ops
	require.Equalf(t, expected.InputSchemas.Same, bytes.Equal(storeCmp.InputSchemasHash.Sum(nil), serverCmp.InputSchemasHash.Sum(nil)), "input schema hashes do not match expected result:\n%x\n%x", storeCmp.InputSchemasHash.Sum(nil), serverCmp.InputSchemasHash.Sum(nil))
	require.Len(t, compare.CreateInputSchemas(storeCmp, serverCmp), expected.InputSchemas.Ops.Create, "number of input schemas that would be created is incorrect")
	require.Len(t, compare.UpdateInputSchemas(storeCmp, serverCmp), expected.InputSchemas.Ops.Update, "number of input schemas that would be updated is incorrect")
	require.Len(t, compare.DeleteInputSchemas(storeCmp, serverCmp), expected.InputSchemas.Ops.Delete, "number of input schemas that would be deleted is incorrect")

	// Compare output schema ops
	require.Equalf(t, expected.OutputSchemas.Same, bytes.Equal(storeCmp.OutputSchemasHash.Sum(nil), serverCmp.OutputSchemasHash.Sum(nil)), "output schema hashes do not match expected result:\n%x\n%x", storeCmp.OutputSchemasHash.Sum(nil), serverCmp.OutputSchemasHash.Sum(nil))
	require.Len(t, compare.CreateOutputSchemas(storeCmp, serverCmp), expected.OutputSchemas.Ops.Create, "number of output schemas that would be created is incorrect")
	require.Len(t, compare.UpdateOutputSchemas(storeCmp, serverCmp), expected.OutputSchemas.Ops.Update, "number of output schemas that would be updated is incorrect")
	require.Len(t, compare.DeleteOutputSchemas(storeCmp, serverCmp), expected.OutputSchemas.Ops.Delete, "number of output schemas that would be deleted is incorrect")
}

// Helper to get the names of a list of tools.
func toolNames(tools []*models.MCPTool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}

// Helper to create a new tool schema for a given tool name and kind.
func toolSchema(toolName, kind, data string) *compare.ToolSchemaData {
	return &compare.ToolSchemaData{
		ToolName: toolName,
		Schema: &models.Schema{
			BaseModel: tidal.BaseModel{ID: ulid.MakeSecure()},
			Name:      toolName + " " + kind + " schema",
			Slug:      "mcp-" + toolName + "-" + kind + "-schema",
			MimeType:  "application/schema+json",
			Version:   "draft-07",
			Data:      sql.NullString{String: data, Valid: true},
		},
	}
}
