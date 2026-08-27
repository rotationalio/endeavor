package mcp

import (
	"context"
	"database/sql"
	"net/http"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/refresh"
	"go.rtnl.ai/endeavor/pkg/oauth"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Capability Resolution
//=============================================================================

// A persisted active tool selection resolves to a provider that can advertise
// and invoke the selected remote tool.
func TestResolverBuildsProviderFromSelectedActiveTools(t *testing.T) {
	// Set up a stateless server that returns a text result.
	testServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Name:        "calculate",
			Description: "Calculate a value.",
			InputSchema: map[string]any{"type": "object"},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{
				Content: []sdk.Content{&sdk.TextContent{Text: "42"}},
			}, nil
		})
	})
	integrationID := ulid.MakeSecure()
	toolID := ulid.MakeSecure()
	experimentID := ulid.MakeSecure()
	integration := &models.Integration{
		Endpoint: sql.NullString{String: testServer.URL, Valid: true},
		AuthType: auth.TypeUnknown,
	}
	integration.ID = integrationID
	storage := &resolverStorage{selection: store.Selection{
		Integrations: []*models.Integration{integration},
		Tools: []*models.MCPTool{{
			IntegrationID: integrationID,
			Name:          "calculate",
			Description:   sql.NullString{String: "Calculate a value.", Valid: true},
			InputSchema: &models.Schema{
				Data: sql.NullString{String: `{"type":"object"}`, Valid: true},
			},
		}},
	}}
	storage.selection.Tools[0].ID = toolID
	resolver := NewResolver(storage, nil)

	// Resolve the persisted experiment selection and invoke its listed tool.
	provider, err := resolver.ResolveProvider(context.Background(), ProviderScope{
		ExperimentID: ulid.NullULID{ULID: experimentID, Valid: true},
	})
	require.NoError(t, err)
	definitions, err := provider.ListTools(context.Background())
	require.NoError(t, err)
	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: integrationID,
		Name:          "calculate",
		Arguments:     []byte(`{"value":21}`),
	})
	require.NoError(t, err)

	// Assert that the resolver exposes only the stored active selection.
	require.Equal(t, []capabilities.ToolDefinition{{
		ToolID:        toolID,
		IntegrationID: integrationID,
		Name:          "calculate",
		Description:   "Calculate a value.",
		InputSchema:   []byte(`{"type":"object"}`),
	}}, definitions)
	require.Equal(t, "call-1", result.CallID)
	require.Len(t, result.Content, 1)
	require.Equal(t, "42", result.Content[0].Text)
}

// A discovered tool can be persisted, selected for an experiment, resolved
// into a provider, and invoked successfully.
func TestRefreshResolveAndInvokeSelectedTool(t *testing.T) {
	// Set up a server that exposes one tool and returns a text result.
	testServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Name:        "calculate",
			Description: "Calculate a value.",
			InputSchema: map[string]any{"type": "object"},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{
				Content: []sdk.Content{&sdk.TextContent{Text: "42"}},
			}, nil
		})
	})
	integration := &models.Integration{
		Endpoint: sql.NullString{String: testServer.URL, Valid: true},
		AuthType: auth.TypeUnknown,
		Status:   types.StatusPending,
	}
	integration.ID = ulid.MakeSecure()
	storage := newApplicationStorage(integration)
	gateway := &Gateway{storage: storage}
	service := refresh.New(storage, gateway.discoverCatalog, integrationStatus)

	// Discover and persist the server catalog, then select the tool for an experiment.
	require.NoError(t, service.Refresh(context.Background(), integration.ID))
	experimentID := ulid.MakeSecure()
	require.NoError(t, storage.selectTool(experimentID, "calculate"))

	// Resolve the experiment's selected tool and invoke it through the provider.
	provider, err := NewResolver(storage, nil).ResolveProvider(context.Background(), ProviderScope{
		ExperimentID: ulid.NullULID{ULID: experimentID, Valid: true},
	})
	require.NoError(t, err)
	definitions, err := provider.ListTools(context.Background())
	require.NoError(t, err)
	require.Len(t, definitions, 1)
	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: integration.ID,
		Name:          definitions[0].Name,
		Arguments:     []byte(`{"value":21}`),
	})
	require.NoError(t, err)

	// Verify the integration state and returned tool result.
	require.Equal(t, auth.TypeNone, integration.AuthType)
	require.Equal(t, types.StatusConnected, integration.Status)
	require.Equal(t, "calculate", definitions[0].Name)
	require.Equal(t, "call-1", result.CallID)
	require.Len(t, result.Content, 1)
	require.Equal(t, "42", result.Content[0].Text)
}

// OAuth-protected tool selections obtain the request client from the durable
// owner-scoped OAuth boundary before connecting to the MCP server.
func TestResolverUsesOAuthClientForOAuthIntegration(t *testing.T) {
	// Set up a stateless server with one tool protected by the test HTTP client.
	testServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{Name: "search", InputSchema: map[string]any{"type": "object"}},
			func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
				return &sdk.CallToolResult{Content: []sdk.Content{
					&sdk.TextContent{Text: "found"},
				}}, nil
			})
	})
	integrationID := ulid.MakeSecure()
	integration := &models.Integration{
		Endpoint: sql.NullString{String: testServer.URL, Valid: true},
		AuthType: auth.TypeOAuth2Client,
	}
	integration.ID = integrationID
	tool := &models.MCPTool{IntegrationID: integrationID, Name: "search"}
	tool.ID = ulid.MakeSecure()
	storage := &resolverStorage{selection: store.Selection{
		Integrations: []*models.Integration{integration},
		Tools:        []*models.MCPTool{tool},
	}}
	oauthClient := &resolverOAuthClient{client: http.DefaultClient, resource: testServer.URL}
	resolver := NewResolver(storage, oauthClient)

	// Resolve and call the selected OAuth-backed tool.
	provider, err := resolver.ResolveProvider(context.Background(), ProviderScope{
		ExperimentID: ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
	})
	require.NoError(t, err)

	// Assert that resolution requested the OAuth client for the expected owner
	// and resource before the tool call is routed.
	require.Equal(t, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: integrationID}, oauthClient.owner)
	require.Equal(t, testServer.URL, oauthClient.resource)

	result, err := provider.InvokeTool(context.Background(), capabilities.ToolCall{
		CallID:        "call-1",
		IntegrationID: integrationID,
		Name:          "search",
		Arguments:     []byte(`{}`),
	})
	require.NoError(t, err)

	// Assert that the routed tool call returned the expected result.
	require.Equal(t, "found", result.Content[0].Text)
}

// Task capability IDs should be passed to storage and resolved into a provider.
func TestResolverUsesExplicitCapabilityScope(t *testing.T) {
	integrationID := ulid.MakeSecure()
	toolID := ulid.MakeSecure()
	integration := &models.Integration{
		Endpoint: sql.NullString{String: "https://mcp.example.com", Valid: true},
		AuthType: auth.TypeUnknown,
	}
	integration.ID = integrationID

	storage := &resolverStorage{selection: store.Selection{
		Integrations: []*models.Integration{integration},
		Tools: []*models.MCPTool{{
			IntegrationID: integrationID,
			Name:          "lookup",
		}},
	}}
	storage.selection.Tools[0].ID = toolID

	provider, err := NewResolver(storage, nil).ResolveProvider(context.Background(), ProviderScope{
		Capabilities: &store.CapabilityIDs{Tools: []ulid.ULID{toolID}},
	})

	require.NoError(t, err)
	require.NotNil(t, provider)
	require.NotNil(t, storage.scope.Capabilities)
	require.Equal(t, []ulid.ULID{toolID}, storage.scope.Capabilities.Tools)
	definitions, err := provider.ListTools(context.Background())
	require.NoError(t, err)
	require.Len(t, definitions, 1)
	require.Equal(t, toolID, definitions[0].ToolID)
}

// Deprecated historical selections remain stored but are not exposed to a
// runtime provider.
func TestResolverExcludesDeprecatedSelectedTools(t *testing.T) {
	// Set up one deprecated selected tool with a valid integration reference.
	integrationID := ulid.MakeSecure()
	experimentID := ulid.MakeSecure()
	integration := &models.Integration{
		Endpoint: sql.NullString{String: "https://mcp.example.com", Valid: true},
	}
	integration.ID = integrationID
	storage := &resolverStorage{selection: store.Selection{
		Integrations: []*models.Integration{integration},
		Tools: []*models.MCPTool{{
			IntegrationID: integrationID,
			Name:          "historical",
			IsDeprecated:  true,
		}},
	}}
	resolver := NewResolver(storage, nil)

	// Resolve the selection.
	provider, err := resolver.ResolveProvider(context.Background(), ProviderScope{
		ExperimentID: ulid.NullULID{ULID: experimentID, Valid: true},
	})
	require.NoError(t, err)
	definitions, err := provider.ListTools(context.Background())
	require.NoError(t, err)

	// Assert that the deprecated tool is not advertised.
	require.Empty(t, definitions)
}

// A resolution request requires exactly one persisted selection scope.
func TestResolverRejectsAmbiguousCapabilityScope(t *testing.T) {
	// Set up a resolver with no selection access because validation should fail first.
	resolver := NewResolver(&resolverStorage{}, nil)

	// Request both supported scope types.
	_, err := resolver.ResolveProvider(context.Background(), ProviderScope{
		ExperimentID: ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
		ReleaseID:    ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
	})

	// Assert that the invalid scope is rejected before storage is accessed.
	require.ErrorContains(t, err, "exactly one capability scope")
}
