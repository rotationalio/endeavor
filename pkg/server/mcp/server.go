package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/server/mcp")

// The shared state of the MCP server package.
var packageState struct {
	sync.RWMutex
	options *RuntimeOptions
	servers []*Server
	router  *gin.Engine
}

// Holds the identity, endpoint, and descriptive details exposed by an MCP server.
type Metadata struct {
	Name        string
	Title       string
	Description string
	Version     string
	Endpoint    string
}

// Groups one SDK server with its route and tool registry.
type Server struct {
	route    string
	registry tools.Registry
	sdk      *sdk.Server
	handler  http.Handler
}

// Adapts neutral tool definitions into an SDK server with shared runtime policy.
// Startup must establish the shared runtime configuration before construction.
func NewServer(metadata Metadata, registry tools.Registry) (*Server, error) {
	options := currentRuntimeOptions()
	if options == nil {
		return nil, ErrInitRequired
	}
	return newServer(metadata, registry, options.Clone())
}

// Builds a server using the shared runtime settings supplied by initialization.
func newServer(metadata Metadata, registry tools.Registry, options *RuntimeOptions) (*Server, error) {
	if err := registry.Validate(); err != nil {
		return nil, err
	}
	if options == nil {
		return nil, ErrInitRequired
	}

	endpointHasLeadingSlash := strings.HasPrefix(metadata.Endpoint, "/")
	endpointHasBackslash := strings.Contains(metadata.Endpoint, "\\")
	endpointIsUnclean := path.Clean(metadata.Endpoint) != metadata.Endpoint
	endpointIsCurrentDirectory := metadata.Endpoint == "."
	invalidEndpoint := endpointHasLeadingSlash ||
		endpointHasBackslash ||
		endpointIsUnclean ||
		endpointIsCurrentDirectory
	if metadata.Endpoint != "" && invalidEndpoint {
		return nil, ErrInvalidServerRoute
	}

	if metadata.Name == "" || metadata.Version == "" {
		return nil, ErrServerMetadataRequired
	}

	server := &Server{
		route:    metadata.Endpoint,
		registry: append(tools.Registry(nil), registry...),
		sdk: sdk.NewServer(&sdk.Implementation{
			Name:        metadata.Name,
			Title:       metadata.Title,
			Description: metadata.Description,
			Version:     metadata.Version,
		}, nil),
	}

	server.syncTools(options)

	server.handler = sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server.sdk },
		&sdk.StreamableHTTPOptions{Stateless: true},
	)
	return server, nil
}

// Synchronizes the SDK-visible tools with the current runtime policy.
func (s *Server) syncTools(options *RuntimeOptions) {
	for _, tool := range s.registry {
		if options.allows(tool.Name, tool.Writes) {
			s.sdk.AddTool(&sdk.Tool{
				Name:        string(tool.Name),
				Description: tool.Description,
				InputSchema: json.RawMessage(append([]byte(nil), tool.InputSchema...)),
			}, s.adaptHandler(tool))
		} else {
			s.sdk.RemoveTools(string(tool.Name))
		}
	}
}

// Wraps a neutral handler with policy checks and SDK result conversion.
func (s *Server) adaptHandler(tool tools.Tool) sdk.ToolHandler {
	return func(ctx context.Context, request *sdk.CallToolRequest) (result *sdk.CallToolResult, err error) {
		ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.tool.call", trace.WithAttributes(
			attribute.String("mcp.tool.name", string(tool.Name)),
		))
		defer func() { spanEnd("MCP tool call completed", err) }()

		if !runtimeAllows(tool.Name, tool.Writes) {
			return toolError("tool is disabled"), nil
		}

		var rawResult json.RawMessage
		rawResult, err = tool.Handler(ctx, request.Params.Arguments)
		if err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.tool.execution.failed",
				attribute.String("mcp.tool.name", string(tool.Name)),
			)
			var safeErr *tools.ToolError
			if errors.As(err, &safeErr) {
				return toolError(safeErr.Message()), nil
			}
			return toolError("tool execution failed"), nil
		}

		var structured any
		if err = json.Unmarshal(rawResult, &structured); err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.tool.output.invalid_json",
				attribute.String("mcp.tool.name", string(tool.Name)),
			)
			return toolError("tool returned an invalid result"), nil
		}

		return &sdk.CallToolResult{
			Content:           []sdk.Content{&sdk.TextContent{Text: string(rawResult)}},
			StructuredContent: structured,
		}, nil
	}
}

// Converts a safe message into an MCP tool error result.
func toolError(message string) *sdk.CallToolResult {
	return &sdk.CallToolResult{
		Content: []sdk.Content{&sdk.TextContent{Text: message}},
		IsError: true,
	}
}

// Enables MCP server for tests with the given options.
func EnableMCPForTest(t *testing.T, options *RuntimeOptions) {
	t.Helper()

	packageState.Lock()
	defer packageState.Unlock()

	original := packageState.options
	t.Cleanup(func() {
		packageState.Lock()
		defer packageState.Unlock()
		packageState.options = original
		if original != nil {
			for _, server := range packageState.servers {
				server.syncTools(original)
			}
		}
	})

	packageState.options = options.Clone()
	if packageState.options != nil {
		for _, server := range packageState.servers {
			server.syncTools(packageState.options)
		}
	}
}
