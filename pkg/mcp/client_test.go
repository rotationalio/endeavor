package mcp

import (
	"context"
	"encoding/json"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Stateless Client Discovery
//=============================================================================

// A stateless client gathers server metadata and every advertised capability
// through one complete paginated catalog discovery.
func TestClientDiscoverCatalog(t *testing.T) {
	destructiveHint := false
	openWorldHint := false
	// Set up a stateless server with paginated tools, resources, and prompts.
	testServer := newMCPTestServerWithOptions(t, &sdk.ServerOptions{
		Instructions: "Use the test capabilities.",
		PageSize:     1,
		Capabilities: &sdk.ServerCapabilities{
			Completions:  &sdk.CompletionCapabilities{},
			Experimental: map[string]any{"beta": true},
			Prompts:      &sdk.PromptCapabilities{ListChanged: true},
			Resources:    &sdk.ResourceCapabilities{ListChanged: false, Subscribe: true},
			Tools:        &sdk.ToolCapabilities{ListChanged: false},
		},
	}, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Meta: sdk.Meta{
				"category": "math",
				"version":  1,
			},
			Annotations: &sdk.ToolAnnotations{
				DestructiveHint: &destructiveHint,
				IdempotentHint:  true,
				OpenWorldHint:   &openWorldHint,
				ReadOnlyHint:    true,
				Title:           "Calculate values",
			},
			Name:        "calculate",
			Title:       "Calculate",
			Description: "Calculate a value.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"input": map[string]any{"type": "number"},
				},
			},
			OutputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"result": map[string]any{"type": "number"},
				},
			},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{}, nil
		})
		server.AddTool(&sdk.Tool{
			Name:        "search",
			Title:       "Search",
			Description: "Search for a value.",
			InputSchema: map[string]any{"type": "object"},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{}, nil
		})
		server.AddResource(&sdk.Resource{
			Meta: sdk.Meta{
				"category": "documentation",
				"version":  1,
			},
			Annotations: &sdk.Annotations{
				Audience:     []sdk.Role{"user", "assistant"},
				LastModified: "2026-08-19T12:00:00Z",
				Priority:     0.75,
			},
			URI:         "resource://readme",
			Name:        "README",
			Title:       "README",
			Description: "Service documentation.",
			MIMEType:    "text/markdown",
			Size:        4096,
		}, func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
			return &sdk.ReadResourceResult{}, nil
		})
		server.AddResource(&sdk.Resource{
			URI:      "resource://changelog",
			Name:     "Changelog",
			Title:    "Changelog",
			MIMEType: "text/markdown",
		}, func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
			return &sdk.ReadResourceResult{}, nil
		})
		server.AddPrompt(&sdk.Prompt{
			Meta: sdk.Meta{
				"category": "writing",
				"version":  1,
			},
			Name:        "summarize",
			Title:       "Summarize",
			Description: "Summarize supplied text.",
			Arguments: []*sdk.PromptArgument{{
				Name:        "text",
				Title:       "Text",
				Description: "Text to summarize.",
				Required:    true,
			}},
		}, func(context.Context, *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
			return &sdk.GetPromptResult{}, nil
		})
		server.AddPrompt(&sdk.Prompt{
			Name:        "translate",
			Title:       "Translate",
			Description: "Translate supplied text.",
		}, func(context.Context, *sdk.GetPromptRequest) (*sdk.GetPromptResult, error) {
			return &sdk.GetPromptResult{}, nil
		})
	})
	client := testClient(t, testServer.URL)

	// Discover the complete server catalog.
	snapshot, err := client.DiscoverCatalog(context.Background())
	require.NoError(t, err)

	// Assert that every converted integration field is preserved.
	var serverInfo struct {
		Name    string `json:"name"`
		Title   string `json:"title"`
		Version string `json:"version"`
	}
	require.NoError(t, json.Unmarshal(snapshot.Integration.ServerInfo, &serverInfo))
	require.Equal(t, "test-mcp-server", serverInfo.Name)
	require.Equal(t, "Test MCP Server", serverInfo.Title)
	require.Equal(t, "1.0.0", serverInfo.Version)
	require.NotEmpty(t, snapshot.Integration.ProtocolVersion)
	require.Equal(t, "Use the test capabilities.", snapshot.Integration.Instructions)
	require.Nil(t, snapshot.Integration.Metadata)

	capabilities := snapshot.Integration.Capabilities
	require.NotNil(t, capabilities)
	require.True(t, capabilities.Completions)
	require.True(t, capabilities.Experimental)
	require.Equal(t, true, capabilities.Prompts.ListChanged)
	require.False(t, capabilities.Resources.ListChanged)
	require.True(t, capabilities.Resources.Subscribe)
	require.False(t, capabilities.Tools.ListChanged)

	// Assert that every converted tool field is preserved.
	require.Len(t, snapshot.Tools, 2)
	toolsByName := make(map[string]catalog.Tool, len(snapshot.Tools))
	for _, tool := range snapshot.Tools {
		toolsByName[tool.Name] = tool
	}
	calculate, ok := toolsByName["calculate"]
	require.True(t, ok)
	require.JSONEq(t, `{"category":"math","version":1}`, string(calculate.Metadata))
	require.Equal(t, "calculate", calculate.Name)
	require.Equal(t, "Calculate", calculate.Title)
	require.Equal(t, "Calculate a value.", calculate.Description)
	require.Len(t, calculate.Annotations, 1)
	require.Equal(t, false, calculate.Annotations[0].DestructiveHint)
	require.True(t, calculate.Annotations[0].IdempotentHint)
	require.Equal(t, false, calculate.Annotations[0].OpenWorldHint)
	require.True(t, calculate.Annotations[0].ReadOnlyHint)
	require.Equal(t, "Calculate values", calculate.Annotations[0].Title)
	require.JSONEq(t, `{"type":"object","properties":{"input":{"type":"number"}}}`, string(calculate.InputSchema))
	require.JSONEq(t, `{"type":"object","properties":{"result":{"type":"number"}}}`, string(calculate.OutputSchema))

	search, ok := toolsByName["search"]
	require.True(t, ok)
	require.Nil(t, search.Metadata)
	require.Equal(t, "search", search.Name)
	require.Equal(t, "Search", search.Title)
	require.Equal(t, "Search for a value.", search.Description)
	require.Nil(t, search.Annotations)
	require.JSONEq(t, `{"type":"object"}`, string(search.InputSchema))
	require.Nil(t, search.OutputSchema)

	// Assert that every converted resource field is preserved.
	require.Len(t, snapshot.Resources, 2)
	resourcesByURI := make(map[string]catalog.Resource, len(snapshot.Resources))
	for _, resource := range snapshot.Resources {
		resourcesByURI[resource.URI] = resource
	}
	readme, ok := resourcesByURI["resource://readme"]
	require.True(t, ok)
	require.JSONEq(t, `{"category":"documentation","version":1}`, string(readme.Metadata))
	require.Equal(t, "resource://readme", readme.URI)
	require.Equal(t, "README", readme.Name)
	require.Equal(t, "README", readme.Title)
	require.Equal(t, "Service documentation.", readme.Description)
	require.Equal(t, "text/markdown", readme.MimeType)
	require.Equal(t, int64(4096), readme.Size)
	require.Len(t, readme.Annotations, 1)
	require.Equal(t, []string{"user", "assistant"}, readme.Annotations[0].Audience)
	require.Equal(t, "2026-08-19T12:00:00Z", readme.Annotations[0].LastModified)
	require.Equal(t, 0.75, readme.Annotations[0].Priority)

	changelog, ok := resourcesByURI["resource://changelog"]
	require.True(t, ok)
	require.Nil(t, changelog.Metadata)
	require.Equal(t, "resource://changelog", changelog.URI)
	require.Equal(t, "Changelog", changelog.Name)
	require.Equal(t, "Changelog", changelog.Title)
	require.Empty(t, changelog.Description)
	require.Equal(t, "text/markdown", changelog.MimeType)
	require.Zero(t, changelog.Size)
	require.Nil(t, changelog.Annotations)

	// Assert that every converted prompt field is preserved.
	require.Len(t, snapshot.Prompts, 2)
	promptsByName := make(map[string]catalog.Prompt, len(snapshot.Prompts))
	for _, prompt := range snapshot.Prompts {
		promptsByName[prompt.Name] = prompt
	}
	summarize, ok := promptsByName["summarize"]
	require.True(t, ok)
	require.JSONEq(t, `{"category":"writing","version":1}`, string(summarize.Metadata))
	require.Equal(t, "summarize", summarize.Name)
	require.Equal(t, "Summarize", summarize.Title)
	require.Equal(t, "Summarize supplied text.", summarize.Description)
	require.Len(t, summarize.Arguments, 1)
	require.Equal(t, "text", summarize.Arguments[0].Name)
	require.Equal(t, "Text", summarize.Arguments[0].Title)
	require.Equal(t, "Text to summarize.", summarize.Arguments[0].Description)
	require.True(t, summarize.Arguments[0].Required)

	translate, ok := promptsByName["translate"]
	require.True(t, ok)
	require.Nil(t, translate.Metadata)
	require.Equal(t, "translate", translate.Name)
	require.Equal(t, "Translate", translate.Title)
	require.Equal(t, "Translate supplied text.", translate.Description)
	require.Nil(t, translate.Arguments)
}

// A paginated server response returns every tool to a direct list operation.
func TestClientListToolsFollowsPagination(t *testing.T) {
	// Set up a server that returns one tool per page.
	testServer := newMCPTestServerWithOptions(t, &sdk.ServerOptions{
		Instructions: "Use the test capabilities.",
		PageSize:     1,
	}, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Name:        "first",
			InputSchema: map[string]any{"type": "object"},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{}, nil
		})
		server.AddTool(&sdk.Tool{
			Name:        "second",
			InputSchema: map[string]any{"type": "object"},
		}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{}, nil
		})
	})
	client := testClient(t, testServer.URL)

	// List every server tool.
	tools, err := client.ListTools(context.Background())
	require.NoError(t, err)

	// Assert that both tool pages are returned.
	require.Len(t, tools, 2)
	require.Equal(t, "first", tools[0].Name)
	require.Equal(t, "second", tools[1].Name)
}

// A direct tool call sends the original JSON arguments and preserves the
// remote content, structured result, and tool-level error flag.
func TestClientCallToolMapsRemoteResult(t *testing.T) {
	// Set up a tool handler that records arguments and returns a rich result.
	var received json.RawMessage
	testServer := newMCPTestServer(t, func(server *sdk.Server) {
		server.AddTool(&sdk.Tool{
			Name:        "calculate",
			InputSchema: map[string]any{"type": "object"},
		}, func(_ context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			received = append(json.RawMessage(nil), request.Params.Arguments...)
			return &sdk.CallToolResult{
				Content: []sdk.Content{&sdk.TextContent{Text: "calculated"}},
				StructuredContent: map[string]any{
					"result": 42,
				},
				IsError: true,
			}, nil
		})
	})
	client := testClient(t, testServer.URL)

	// Call the server using raw caller-provided JSON arguments.
	result, err := client.CallTool(context.Background(), "calculate", json.RawMessage(`{"input":21}`))
	require.NoError(t, err)

	// Assert that the client selected the expected route and preserved its result.
	require.JSONEq(t, `{"input":21}`, string(received))
	require.True(t, result.IsError)
	require.Len(t, result.Content, 1)
	require.Equal(t, "calculated", result.Content[0].(*sdk.TextContent).Text)
	require.Equal(t, map[string]any{"result": float64(42)}, result.StructuredContent)
}

//=============================================================================
// Test Helpers
//=============================================================================

// testClient creates a client connected to one test server endpoint.
func testClient(t *testing.T, endpoint string) *Client {
	t.Helper()
	client, err := NewClient(context.Background(), ConnectionConfig{
		IntegrationID: ulid.MakeSecure(),
		Endpoint:      endpoint,
	}, nil)
	require.NoError(t, err)
	return client
}
