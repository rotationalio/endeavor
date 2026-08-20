package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Tool Provider
//=============================================================================

// A selected tool is advertised with its persisted schema and routes a model
// call to the original MCP tool name.
func TestToolProviderListsAndInvokesSelectedTool(t *testing.T) {
	// Set up a server that returns text and structured content from one tool call.
	var receivedArguments json.RawMessage
	testServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Name:        "calculate",
			Description: "Calculate a value.",
			InputSchema: map[string]any{"type": "object"},
		}, func(_ context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			receivedArguments = append(json.RawMessage(nil), request.Params.Arguments...)
			return &sdk.CallToolResult{
				Content: []sdk.Content{&sdk.TextContent{Text: "42"}},
				StructuredContent: map[string]any{
					"value": 42,
				},
				IsError: true,
			}, nil
		})
	})
	integrationID := ulid.MakeSecure()
	toolID := ulid.MakeSecure()
	provider := NewToolProvider(
		map[ulid.ULID]*Client{integrationID: testClient(t, testServer.URL)},
		[]SelectedTool{{
			ID:            toolID,
			IntegrationID: integrationID,
			MCPName:       "calculate",
			Description:   "Calculate a value.",
			InputSchema:   json.RawMessage(`{"type":"object"}`),
		}},
	)

	// List the model-facing definition and invoke it with JSON arguments.
	definitions, err := provider.ListTools(context.Background())
	require.NoError(t, err)
	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: integrationID,
		Name:          "calculate",
		Arguments:     json.RawMessage(`{"value":21}`),
	})
	require.NoError(t, err)

	// Assert that the provider preserves the selection, arguments, and result data.
	require.Equal(t, []capabilities.ToolDefinition{{
		ToolID:        toolID,
		IntegrationID: integrationID,
		Name:          "calculate",
		Description:   "Calculate a value.",
		InputSchema:   json.RawMessage(`{"type":"object"}`),
	}}, definitions)
	require.JSONEq(t, `{"value":21}`, string(receivedArguments))
	require.Equal(t, "call-1", result.CallID)
	require.True(t, result.IsError)
	require.Len(t, result.Content, 1)
	require.Equal(t, "text", result.Content[0].Type)
	require.Equal(t, "42", result.Content[0].Text)
	require.Equal(t, map[string]any{"value": float64(42)}, result.Metadata["structuredContent"])
}

// Matching names from different integrations receive stable namespaced routes
// so both selected tools remain reachable.
func TestToolProviderNamespacesDuplicateToolNames(t *testing.T) {
	// Set up two selected tools that expose the same remote MCP name.
	firstIntegrationID := ulid.MakeSecure()
	secondIntegrationID := ulid.MakeSecure()
	provider := NewToolProvider(nil, []SelectedTool{
		{ID: ulid.MakeSecure(), IntegrationID: secondIntegrationID, MCPName: "search"},
		{ID: ulid.MakeSecure(), IntegrationID: firstIntegrationID, MCPName: "search"},
	})

	// List the model-facing definitions.
	definitions, err := provider.ListTools(context.Background())
	require.NoError(t, err)

	// Assert that each definition has an unambiguous integration-qualified name.
	require.Len(t, definitions, 2)
	require.Equal(t, namespacedName(firstIntegrationID, "search"), definitions[0].Name)
	require.Equal(t, namespacedName(secondIntegrationID, "search"), definitions[1].Name)
}

// Duplicate remote names route through their model-facing namespaces to the
// client that belongs to the selected integration.
func TestToolProviderRoutesNamespacedToolsToSelectedIntegration(t *testing.T) {
	// Set up two servers that expose the same remote tool name with distinct results.
	firstServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{Name: "search", InputSchema: map[string]any{"type": "object"}},
			func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
				return &sdk.CallToolResult{Content: []sdk.Content{
					&sdk.TextContent{Text: "first integration"},
				}}, nil
			})
	})
	secondServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{Name: "search", InputSchema: map[string]any{"type": "object"}},
			func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
				return &sdk.CallToolResult{Content: []sdk.Content{
					&sdk.TextContent{Text: "second integration"},
				}}, nil
			})
	})
	firstIntegrationID := ulid.MakeSecure()
	secondIntegrationID := ulid.MakeSecure()
	provider := NewToolProvider(
		map[ulid.ULID]*Client{
			firstIntegrationID:  testClient(t, firstServer.URL),
			secondIntegrationID: testClient(t, secondServer.URL),
		},
		[]SelectedTool{
			{ID: ulid.MakeSecure(), IntegrationID: secondIntegrationID, MCPName: "search"},
			{ID: ulid.MakeSecure(), IntegrationID: firstIntegrationID, MCPName: "search"},
		},
	)

	// Invoke each model-facing route.
	firstResult, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "first-call",
		IntegrationID: firstIntegrationID,
		Name:          namespacedName(firstIntegrationID, "search"),
		Arguments:     json.RawMessage(`{}`),
	})
	require.NoError(t, err)
	secondResult, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "second-call",
		IntegrationID: secondIntegrationID,
		Name:          namespacedName(secondIntegrationID, "search"),
		Arguments:     json.RawMessage(`{}`),
	})
	require.NoError(t, err)

	// Assert that each namespace selects the intended integration client.
	require.Equal(t, "first integration", firstResult.Content[0].Text)
	require.Equal(t, "second integration", secondResult.Content[0].Text)
}

// A call cannot invoke a tool that is absent from the persisted selection.
func TestToolProviderRejectsUnselectedTool(t *testing.T) {
	// Set up an empty provider with no selected routes.
	provider := NewToolProvider(nil, nil)

	// Invoke a model-facing tool name that was never selected.
	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID: "call-1",
		Name:   "not-selected",
	})

	// Assert that no remote call occurs and the original call ID is retained.
	require.ErrorIs(t, err, ErrToolNotSelected)
	require.Equal(t, "call-1", result.CallID)
}

// A call with the wrong integration ID cannot use another integration's route.
func TestToolProviderRejectsWrongIntegration(t *testing.T) {
	integrationID := ulid.MakeSecure()
	provider := NewToolProvider(nil, []SelectedTool{{
		ID:            ulid.MakeSecure(),
		IntegrationID: integrationID,
		MCPName:       "calculate",
	}})

	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: ulid.MakeSecure(),
		Name:          "calculate",
	})

	require.ErrorIs(t, err, ErrToolNotSelected)
	require.Equal(t, "call-1", result.CallID)
}

// A selected route without its integration client cannot invoke a remote tool.
func TestToolProviderRejectsMissingIntegrationClient(t *testing.T) {
	integrationID := ulid.MakeSecure()
	provider := NewToolProvider(nil, []SelectedTool{{
		ID:            ulid.MakeSecure(),
		IntegrationID: integrationID,
		MCPName:       "calculate",
	}})

	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: integrationID,
		Name:          "calculate",
	})

	require.ErrorIs(t, err, ErrIntegrationNotFound)
	require.Equal(t, "call-1", result.CallID)
}

// Remote MCP failures are returned without losing the model call identity.
func TestToolProviderPropagatesRemoteFailure(t *testing.T) {
	testServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Name:        "calculate",
			InputSchema: map[string]any{"type": "object"},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return nil, errors.New("remote tool failure")
		})
	})
	integrationID := ulid.MakeSecure()
	provider := NewToolProvider(
		map[ulid.ULID]*Client{integrationID: testClient(t, testServer.URL)},
		[]SelectedTool{{
			ID:            ulid.MakeSecure(),
			IntegrationID: integrationID,
			MCPName:       "calculate",
		}},
	)

	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: integrationID,
		Name:          "calculate",
	})

	require.ErrorContains(t, err, "remote tool failure")
	require.Equal(t, "call-1", result.CallID)
}
