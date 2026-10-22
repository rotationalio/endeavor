package mcp

import (
	"context"
	"encoding/json"

	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//================================================================
// Tool interfaces
//================================================================

// ToolID identifies an MCP tool.
type ToolID = ulid.ULID

// ServerID identifies the MCP server that owns a tool.
type ServerID = ulid.ULID

// Tool describes a remote tool.
type Tool struct {
	ID          ToolID
	ServerName  string // MCP integration name (normalized)
	Name        string
	Description string
	InputSchema json.RawMessage
}

// ToolRecord associates a tool definition with its server.
type ToolRecord struct {
	Tool     Tool
	ServerID ServerID
}

// ToolStore loads the requested tools.
type ToolStore interface {
	LoadTools(context.Context, []ToolID) ([]ToolRecord, error)
}

// ToolResult contains tool result data.
//
// TODO(MCP-multimodal): introduce explicit non-text variants when supported.
type ToolResult struct {
	Text              []string
	StructuredContent json.RawMessage
}

// ToolError separates safe corrective information for the model from diagnostic
// details.
type ToolError struct {
	Correctable bool   // The model may correct the request.
	Message     string // Message for the model if Correctable.
	Cause       error  // Original error cause; not for the model.
}

// ToolClient executes tools by name on its MCP server.
type ToolClient interface {
	ExecuteTool(ctx context.Context, name string, args json.RawMessage) (ToolResult, error)
}

// ToolClientFactory returns a client for the MCP server.
type ToolClientFactory interface {
	NewToolClient(context.Context, ServerID) (ToolClient, error)
}

// ToolUsage contains attempted dispatches, failures, and durations for a server.
type ToolUsage struct {
	ServerID    ServerID
	Invocations uint64
	Errors      uint64
	Latencies   []time.Duration
}

// ToolSet provides access to a set of tools, loaded from a [ToolLoader].
type ToolSet interface {
	Definitions() []Tool
	ServerID(ToolID) (ServerID, bool)
	ExecuteTool(context.Context, ToolID, json.RawMessage) (ToolResult, error)
	Usage() []ToolUsage
}

// ToolLoader loads and binds the selected tools to one tool set.
type ToolLoader interface {
	LoadTools(context.Context, []ToolID) (ToolSet, error)
}

// UsageRecorder saves usage data for MCP servers.
type UsageRecorder interface {
	RecordToolUsage(context.Context, []ToolUsage) error
}

//================================================================
// Tool implementations
//================================================================

// Error returns the model-safe tool message.
func (e *ToolError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return "MCP tool execution failed."
}

// Unwrap returns the original error.
func (e *ToolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// toolRoute binds one selected tool to its server and client.
type toolRoute struct {
	serverID   ServerID
	remoteName string
	client     ToolClient
}

// toolSet provides tool execution services for a given set of tools.
type toolSet struct {
	definitions []Tool
	routes      map[ToolID]toolRoute
	usage       map[ServerID]ToolUsage
	usageOrder  []ServerID
}

var _ ToolSet = (*toolSet)(nil)

// Definitions returns the definitions bound to the tool set.
func (s *toolSet) Definitions() []Tool {
	definitions := make([]Tool, len(s.definitions))
	for i, definition := range s.definitions {
		definitions[i] = definition
		definitions[i].InputSchema = append(json.RawMessage(nil), definition.InputSchema...)
	}
	return definitions
}

// ServerID returns the selected tool's server identity.
func (s *toolSet) ServerID(id ToolID) (ServerID, bool) {
	route, ok := s.routes[id]
	if !ok {
		return ulid.Zero, false
	}
	return route.serverID, true
}

// ExecuteTool executes the tool with the given ID and arguments. If the tool
// is not bound to this tool set, returns an error.
func (s *toolSet) ExecuteTool(ctx context.Context, id ToolID, arguments json.RawMessage) (result ToolResult, err error) {
	route, ok := s.routes[id]
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.tools.execute", trace.WithAttributes(
		attribute.String("mcp.tool_id", id.String()),
	))
	defer func() { spanEnd("MCP tool execution completed", err) }()
	if !ok {
		teltrace.AddSpanEvent(ctx, "mcp.tools.route.not_selected")
		return ToolResult{}, ErrToolNotSelected
	}

	started := time.Now()
	defer func() {
		usage := s.usage[route.serverID]
		usage.Invocations++
		if err != nil {
			usage.Errors++
		}
		usage.Latencies = append(usage.Latencies, time.Since(started))
		s.usage[route.serverID] = usage
	}()

	result, err = route.client.ExecuteTool(ctx, route.remoteName, append(json.RawMessage(nil), arguments...))
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.tools.dispatch.failed",
			attribute.String("mcp.server_id", route.serverID.String()),
		)

	}
	return result, err
}

// Usage returns the tool usage snapshot for executions so far for this tool set.
func (s *toolSet) Usage() []ToolUsage {
	usage := make([]ToolUsage, 0, len(s.usageOrder))
	for _, serverID := range s.usageOrder {
		item := s.usage[serverID]
		item.Latencies = append([]time.Duration(nil), item.Latencies...)
		usage = append(usage, item)
	}
	return usage
}

// NewToolClient wraps an MCP client for the neutral tool API.
func NewToolClient(client *Client) ToolClient {
	return &toolClient{client: client}
}

// toolClient wraps the MCP client for the neutral tool API.
type toolClient struct {
	client *Client
}

// ExecuteTool executes the tool with the given name and arguments.
func (c *toolClient) ExecuteTool(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	result, err := c.client.CallTool(ctx, name, arguments)
	if err != nil {
		return ToolResult{}, err
	}
	return convertToolResult(result)
}

// convertToolResult converts supported SDK result content into the neutral form.
func convertToolResult(result *sdk.CallToolResult) (ToolResult, error) {
	if result == nil {
		return ToolResult{}, errors.New("MCP server returned an empty tool result")
	}

	if result.IsError {
		return ToolResult{}, &ToolError{
			Correctable: true,
			Message:     "The MCP tool could not complete this request. Check the arguments before trying again.",
			Cause:       ErrToolCallFailed,
		}
	}

	text := make([]string, 0, len(result.Content))
	for _, content := range result.Content {
		switch content := content.(type) {
		case *sdk.TextContent:
			if content == nil {
				return ToolResult{}, errors.New("MCP server returned empty text content")
			}
			text = append(text, content.Text)
		default:
			// TODO(MCP-multimodal): add explicit non-text variants when supported.
			return ToolResult{}, errors.Fmt("unsupported MCP result content %T", content)
		}
	}

	var structured json.RawMessage
	if result.StructuredContent != nil {
		var err error
		if structured, err = json.Marshal(result.StructuredContent); err != nil {
			return ToolResult{}, errors.Fmt("encode MCP structured result: %w", err)
		}
	}

	return ToolResult{Text: text, StructuredContent: structured}, nil
}
