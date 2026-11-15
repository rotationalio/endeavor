package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/server/mcp")

// The shared route/server state is changed only during startup.
var packageState struct {
	sync.RWMutex
	settings *serverConfig // Set once during Init; read through getSettings.
	servers  []*Server
	router   *gin.Engine
}

// Metadata describes an MCP server exposed by Endeavor.
type Metadata struct {
	Name        string
	Title       string
	Description string
	Version     string
	Endpoint    string
}

// Server adapts a neutral tool registry to the MCP SDK and HTTP transport.
type Server struct {
	route    string
	registry tools.Registry
	config   *serverConfig
	sdk      *sdk.Server
	handler  http.Handler
}

// NewServer builds a server using the startup configuration established by Init.
func NewServer(metadata Metadata, registry tools.Registry) (*Server, error) {
	cfg := getSettings()
	if cfg == nil {
		return nil, ErrInitRequired
	}
	return newServer(metadata, instrumentTools(registry, attribute.String("mcp.endpoint", path.Join("/mcp", metadata.Endpoint))), cfg)
}

// Validates endpoint metadata and adapts one neutral registry to the MCP SDK.
func newServer(metadata Metadata, registry tools.Registry, cfg *serverConfig) (*Server, error) {
	if err := registry.Validate(); err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, ErrInitRequired
	}

	// Validate endpoint
	endpointHasLeadingSlash := strings.HasPrefix(metadata.Endpoint, "/")
	endpointHasBackslash := strings.Contains(metadata.Endpoint, "\\")
	endpointIsUnclean := path.Clean(metadata.Endpoint) != metadata.Endpoint
	endpointIsCurrentDirectory := metadata.Endpoint == "."
	invalidEndpoint := endpointHasLeadingSlash || endpointHasBackslash || endpointIsUnclean || endpointIsCurrentDirectory
	if metadata.Endpoint != "" && invalidEndpoint {
		return nil, ErrInvalidServerRoute
	}
	if metadata.Name == "" || metadata.Version == "" {
		return nil, ErrServerMetadataRequired
	}

	// Prepare and return server
	server := &Server{
		route:    metadata.Endpoint,
		registry: append(tools.Registry(nil), registry...),
		config:   cfg,
		sdk: sdk.NewServer(&sdk.Implementation{
			Name:        metadata.Name,
			Title:       metadata.Title,
			Description: metadata.Description,
			Version:     metadata.Version,
		}, nil),
	}
	server.registerTools()

	options := &sdk.StreamableHTTPOptions{Stateless: true}
	if !cfg.disableHandlerLogging {
		options.Logger = rlog.Default().Logger
	}

	server.handler = sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server.sdk },
		options,
	)
	return server, nil
}

// Exposes policy-approved tools to the SDK with their schemas and behavior hints.
func (s *Server) registerTools() {
	for _, tool := range s.registry {
		if !s.config.allows(tool.Name, tool.Behavior) {
			continue
		}
		serverTool := &sdk.Tool{
			Name:        string(tool.Name),
			Description: tool.Description,
			InputSchema: json.RawMessage(append([]byte(nil), tool.InputSchema...)),
			Annotations: &sdk.ToolAnnotations{
				ReadOnlyHint:    tool.Behavior.ReadOnly,
				DestructiveHint: new(tool.Behavior.Destructive),
				IdempotentHint:  tool.Behavior.Idempotent,
				OpenWorldHint:   new(false),
			},
		}
		s.sdk.AddTool(serverTool, s.adaptHandler(tool))
	}
}

// Converts neutral handler results into the shared MCP response format.
func (s *Server) adaptHandler(tool tools.Tool) sdk.ToolHandler {
	return func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		var raw json.RawMessage
		if request != nil && request.Params != nil {
			raw = request.Params.Arguments
		}
		if !s.config.allows(tool.Name, tool.Behavior) {
			return toolError("tool execution failed"), nil
		}
		if len(raw) == 0 {
			raw = json.RawMessage(`{}`)
		}

		result, err := tool.Handler(ctx, raw)
		if err != nil {
			return toolError(safeToolMessage(err)), nil
		}
		var structured map[string]any
		if err = json.Unmarshal(result, &structured); err != nil || structured == nil {
			return toolError("tool returned an invalid result"), nil
		}
		return &sdk.CallToolResult{
			Content:           []sdk.Content{&sdk.TextContent{Text: string(result)}},
			StructuredContent: structured,
		}, nil
	}
}

// Copies the registry and instruments its handlers without changing their tool contracts.
func instrumentTools(registry tools.Registry, attributes ...attribute.KeyValue) tools.Registry {
	instrumented := make(tools.Registry, len(registry))
	for i, tool := range registry {
		instrumented[i] = instrumentTool(tool, attributes...)
	}
	return instrumented
}

// Gives actual tool executions one shared validation, trace, and metrics path.
func instrumentTool(tool tools.Tool, attributes ...attribute.KeyValue) tools.Tool {
	if tool.Handler == nil {
		return tool
	}
	spanAttrs := toolTraceAttributes(tool, attributes...)
	handle := tool.Handler
	after := tool.After
	tool.After = nil // The post-hook runs here for both direct and delegated calls.
	tool.Handler = func(ctx context.Context, raw json.RawMessage) (result json.RawMessage, err error) {
		ctx, span := tracer.Start(ctx, "mcp.tool.call", trace.WithAttributes(spanAttrs...))
		started := time.Now()
		defer func() {
			if err != nil {
				recordToolFailure(ctx, err, spanAttrs...)
			} else {
				span.SetStatus(codes.Ok, "MCP tool call completed")
			}
			recordToolCall(ctx, tool.Name, raw, result, err == nil, time.Since(started), attributes...)
			span.End()
		}()

		// Run the same handler and post-hook before checking the shared output contract.
		result, err = handle(ctx, raw)
		if err != nil {
			return result, err
		}
		if after != nil {
			if err = after(ctx, result); err != nil {
				return result, err
			}
		}
		var structured map[string]any
		if err = json.Unmarshal(result, &structured); err != nil || structured == nil {
			return result, tools.NewToolError("tool returned an invalid result", err).WithOutcome(tools.OutcomeInternal)
		}
		return result, nil
	}
	return tool
}

// Identifies the executed tool and schema without recording any argument values.
func toolTraceAttributes(tool tools.Tool, attributes ...attribute.KeyValue) []attribute.KeyValue {
	schemaSum := sha256.Sum256(tool.InputSchema)
	return append([]attribute.KeyValue{
		attribute.String("mcp.tool.name", string(tool.Name)),
		attribute.String("mcp.tool.input_schema.hash", hex.EncodeToString(schemaSum[:8])),
	}, attributes...)
}

// Records safe failure details on the current tool span, never the raw cause.
func recordToolFailure(ctx context.Context, err error, attributes ...attribute.KeyValue) {
	outcome := tools.OutcomeInternal
	attributes = append([]attribute.KeyValue(nil), attributes...)
	if safeErr, ok := errors.AsType[*tools.ToolError](err); ok {
		if safeErr.Outcome() != "" {
			outcome = safeErr.Outcome()
		}
		if safeErr.Category() != "" {
			attributes = append(attributes, attribute.String("mcp.tool.input.error_category", safeErr.Category()))
		}
		if safeErr.Field() != "" {
			attributes = append(attributes, attribute.String("mcp.tool.input.error_field", safeErr.Field()))
		}
	}
	attributes = append(attributes, attribute.String("mcp.tool.error.outcome", outcome))
	teltrace.AddSpanEvent(ctx, "mcp.tool.execution.failed", attributes...)
	trace.SpanFromContext(ctx).SetStatus(codes.Error, safeToolMessage(err))
}

// Returns only the caller-safe message, hiding unexpected errors and decoder causes.
func safeToolMessage(err error) string {
	if safeErr, ok := errors.AsType[*tools.ToolError](err); ok {
		return safeErr.Message()
	}
	return "tool execution failed"
}

// Builds an MCP error result containing only a caller-safe message.
func toolError(message string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: message}}, IsError: true}
}
