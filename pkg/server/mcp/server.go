package mcp

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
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
	return newServer(metadata, registry, cfg)
}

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

		// Log the schema hash so clients and server can be compared.
		rlog.InfoAttrs(context.Background(), "MCP tool registered",
			slog.String("mcp.server", s.route),
			slog.String("mcp.tool.name", string(tool.Name)),
			slog.String("mcp.tool.schema_hash", tool.SchemaHash()),
		)
	}
}

func (s *Server) adaptHandler(tool tools.Tool) sdk.ToolHandler {
	// The schema is fixed once the tool is registered, so hash it once.
	schemaHash := tool.SchemaHash()
	return func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.tool.call", trace.WithAttributes(
			attribute.String("mcp.tool.name", string(tool.Name)),
			attribute.String("mcp.tool.schema_hash", schemaHash),
		))
		var executionErr error
		var raw json.RawMessage
		var result json.RawMessage
		success := false
		started := time.Now()
		defer func() {
			spanEnd("MCP tool call completed", executionErr)
			recordToolCall(ctx, tool, raw, result, success, time.Since(started))
		}()

		if request != nil && request.Params != nil {
			raw = request.Params.Arguments
		}
		if !s.config.allows(tool.Name, tool.Behavior) {
			return toolError("tool is disabled"), nil
		}
		if len(raw) == 0 {
			raw = json.RawMessage(`{}`)
		}
		result, err := tool.Handler(ctx, raw)
		if err != nil {
			executionErr = err
			teltrace.AddSpanEvent(ctx, "mcp.tool.execution.failed", attribute.String("mcp.tool.name", string(tool.Name)))
			var safeErr *tools.ToolError
			if errors.As(err, &safeErr) {
				// Log the field path of decode failures, never argument values.
				// Attribute the failure to the tool tool_call dispatched to, if any.
				failed := tool
				if dispatched := safeErr.Dispatched(); dispatched != nil {
					failed = *dispatched
				}
				if safeErr.IsDecodeFailure() && len(failed.InputSchema) > 0 {
					field := safeErr.Field()
					if field == "" {
						field = "unknown"
					}
					rlog.WarnAttrs(ctx, "MCP tool arguments failed decoding",
						slog.String("mcp.tool.name", string(failed.Name)),
						slog.String("mcp.tool.schema_hash", failed.SchemaHash()),
						slog.String("mcp.tool.field", field),
						slog.String("error_type", safeErr.CauseType()),
					)
				}
				return toolError(safeErr.Message()), nil
			}
			return toolError("tool execution failed"), nil
		}

		// Execute post-hook if present.
		if tool.After != nil {
			if err = tool.After(ctx, result); err != nil {
				executionErr = err
				return toolError(err.Error()), nil
			}
		}

		var structured map[string]any
		if err = json.Unmarshal(result, &structured); err != nil || structured == nil {
			if err == nil {
				err = errors.New("tool output must be a JSON object")
			}
			executionErr = err
			teltrace.AddSpanEvent(ctx, "mcp.tool.output.invalid_json", attribute.String("mcp.tool.name", string(tool.Name)))
			return toolError("tool returned an invalid result"), nil
		}
		success = true
		return &sdk.CallToolResult{
			Content:           []sdk.Content{&sdk.TextContent{Text: string(result)}},
			StructuredContent: structured,
		}, nil
	}
}

func toolError(message string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: message}}, IsError: true}
}
