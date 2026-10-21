package mcp

import (
	"context"
	"encoding/json"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/errors"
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
	usage       []ToolUsage
}

var _ ToolSet = (*toolSet)(nil)

// Definitions returns the definitions bound to the tool set.
func (s *toolSet) Definitions() []Tool {
	// TODO(MCP): return an independent definition snapshot in Stage 2.
	return nil
}

// ExecuteTool executes the tool with the given ID and arguments. If the tool
// is not bound to this tool set, returns an error.
func (s *toolSet) ExecuteTool(ctx context.Context, id ToolID, arguments json.RawMessage) (ToolResult, error) {
	// TODO(MCP): dispatch and record usage in Stage 2.
	return ToolResult{}, errors.ErrUnsupported
}

// Usage returns the tool usage snapshot for executions so far for this tool set.
func (s *toolSet) Usage() []ToolUsage {
	// TODO(MCP): return an independent usage snapshot in Stage 2.
	return nil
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
	// TODO(MCP): wrap Client.CallTool and convert results in Stage 2.
	return ToolResult{}, errors.ErrUnsupported
}

// convertToolResult converts supported SDK result content into the neutral form.
// TODO(MCP-multimodal): add explicit non-text variants when supported.
func convertToolResult(result *sdk.CallToolResult) (ToolResult, error) {
	// TODO(MCP): convert text and structured content in Stage 2.
	return ToolResult{}, errors.ErrUnsupported
}
