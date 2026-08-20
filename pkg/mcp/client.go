package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

// NewClient constructs a client for one MCP integration. The supplied HTTP
// client may be anonymous or authenticated by OAuth.
func NewClient(_ context.Context, config ConnectionConfig, httpClient *http.Client) (*Client, error) {
	if config.IntegrationID.IsZero() {
		return nil, fmt.Errorf("mcp: integration id is required")
	}
	if config.Endpoint == "" {
		return nil, fmt.Errorf("mcp: endpoint is required")
	}
	endpoint, err := url.Parse(config.Endpoint)
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" {
		return nil, fmt.Errorf("mcp: invalid endpoint %q", config.Endpoint)
	}
	if endpoint.Scheme != "http" && endpoint.Scheme != "https" {
		return nil, fmt.Errorf("mcp: unsupported endpoint scheme %q", endpoint.Scheme)
	}

	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	client := sdk.NewClient(
		&sdk.Implementation{
			Name:    pkg.Slug,
			Title:   pkg.Title,
			Version: pkg.Version(true),
		},
		&sdk.ClientOptions{
			// Endeavor does not use roots, sampling, elicitation, or server
			// initiated notifications. An empty capability object also avoids
			// advertising deprecated legacy capabilities.
			Capabilities: &sdk.ClientCapabilities{},
		},
	)
	transport := &sdk.StreamableClientTransport{
		Endpoint:             endpoint.String(),
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true, // do not accept server-initiated messages
		MaxRetries:           -1,   // disable retrying; handle this ourselves
	}

	return &Client{
		integrationID: config.IntegrationID,
		endpoint:      endpoint.String(),
		sdk:           client,
		transport:     transport,
	}, nil
}

// newSession creates a request-local SDK connection. The SDK uses the
// stateless server/discover exchange for the current protocol and no session
// is retained after the operation completes.
func (c *Client) newSession(ctx context.Context) (*sdk.ClientSession, error) {
	transport := *c.transport
	return c.sdk.Connect(ctx, &transport, nil)
}

// ListTools discovers every tool exposed by the server.
func (c *Client) ListTools(ctx context.Context) (all []*sdk.Tool, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.client.list_tools", trace.WithAttributes(
		attribute.String("mcp.integration_id", c.integrationID.String()),
	))
	defer func() { end("MCP tools listed", err) }()

	session, err := c.newSession(ctx)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP tool listing connection failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
		)
		return nil, mapOAuthError(err)
	}
	defer session.Close()

	all, err = listTools(ctx, session)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP tool listing failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
		)
		return nil, mapOAuthError(err)
	}

	teltrace.AddSpanEvent(ctx, "mcp.client.tools.listed",
		attribute.Int("mcp.tool_count", len(all)),
	)
	return all, nil
}

// listTools retrieves every tool through an existing request-local session.
func listTools(ctx context.Context, session *sdk.ClientSession) (all []*sdk.Tool, err error) {
	var cursor string
	for {
		var params *sdk.ListToolsParams
		if cursor != "" {
			params = &sdk.ListToolsParams{Cursor: cursor}
		}
		result, err := session.ListTools(ctx, params)
		if err != nil {
			return nil, err
		}
		all = append(all, result.Tools...)
		if result.NextCursor == "" || result.NextCursor == cursor {
			break
		}
		cursor = result.NextCursor
	}
	return all, nil
}

// CallTool invokes one remote tool using the request's original JSON arguments.
func (c *Client) CallTool(ctx context.Context, name string, arguments json.RawMessage) (result *sdk.CallToolResult, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.client.call_tool", trace.WithAttributes(
		attribute.String("mcp.integration_id", c.integrationID.String()),
		attribute.String("mcp.tool_name", name),
	))
	defer func() { end("MCP tool invoked", err) }()

	session, err := c.newSession(ctx)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP tool invocation connection failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
			slog.String("tool_name", name),
		)
		return nil, mapOAuthError(err)
	}
	defer session.Close()

	result, err = session.CallTool(ctx, &sdk.CallToolParams{
		Name:      name,
		Arguments: arguments,
	})
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP tool invocation failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
			slog.String("tool_name", name),
		)
		return nil, mapOAuthError(err)
	}
	teltrace.AddSpanEvent(ctx, "mcp.client.tool.called",
		attribute.Bool("mcp.tool_error", result.IsError),
	)
	return result, nil
}

// ListResources discovers every resource exposed by the server.
func (c *Client) ListResources(ctx context.Context) (all []*sdk.Resource, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.client.list_resources", trace.WithAttributes(
		attribute.String("mcp.integration_id", c.integrationID.String()),
	))
	defer func() { end("MCP resources listed", err) }()

	session, err := c.newSession(ctx)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP resource listing connection failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
		)
		return nil, mapOAuthError(err)
	}
	defer session.Close()

	all, err = listResources(ctx, session)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP resource listing failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
		)
		return nil, mapOAuthError(err)
	}
	teltrace.AddSpanEvent(ctx, "mcp.client.resources.listed",
		attribute.Int("mcp.resource_count", len(all)),
	)
	return all, nil
}

// listResources retrieves every resource through an existing request-local session.
func listResources(ctx context.Context, session *sdk.ClientSession) (all []*sdk.Resource, err error) {
	var cursor string
	for {
		var params *sdk.ListResourcesParams
		if cursor != "" {
			params = &sdk.ListResourcesParams{Cursor: cursor}
		}
		result, err := session.ListResources(ctx, params)
		if err != nil {
			return nil, err
		}
		all = append(all, result.Resources...)
		if result.NextCursor == "" || result.NextCursor == cursor {
			return all, nil
		}
		cursor = result.NextCursor
	}
}

// ListPrompts discovers every prompt exposed by the server.
func (c *Client) ListPrompts(ctx context.Context) (all []*sdk.Prompt, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.client.list_prompts", trace.WithAttributes(
		attribute.String("mcp.integration_id", c.integrationID.String()),
	))
	defer func() { end("MCP prompts listed", err) }()

	session, err := c.newSession(ctx)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP prompt listing connection failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
		)
		return nil, mapOAuthError(err)
	}
	defer session.Close()

	all, err = listPrompts(ctx, session)
	if err != nil {
		rlog.ErrorAttrs(ctx, "MCP prompt listing failed",
			slog.Any("error", err),
			slog.String("integration_id", c.integrationID.String()),
		)
		return nil, mapOAuthError(err)
	}
	teltrace.AddSpanEvent(ctx, "mcp.client.prompts.listed",
		attribute.Int("mcp.prompt_count", len(all)),
	)
	return all, nil
}

// listPrompts retrieves every prompt through an existing request-local session.
func listPrompts(ctx context.Context, session *sdk.ClientSession) (all []*sdk.Prompt, err error) {
	var cursor string
	for {
		var params *sdk.ListPromptsParams
		if cursor != "" {
			params = &sdk.ListPromptsParams{Cursor: cursor}
		}
		result, err := session.ListPrompts(ctx, params)
		if err != nil {
			return nil, err
		}
		all = append(all, result.Prompts...)
		if result.NextCursor == "" || result.NextCursor == cursor {
			return all, nil
		}
		cursor = result.NextCursor
	}
}
