package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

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

// Groups one SDK server with its route, tool registry, and runtime policy.
type Server struct {
	route    string
	registry tools.Registry
	sdk      *sdk.Server
	handler  http.Handler
	runtime  *RuntimeOptions
}

// Adapts neutral tool definitions into an SDK server with shared runtime policy.
// Startup must establish the shared runtime configuration before construction.
func NewServer(metadata Metadata, registry tools.Registry) (*Server, error) {
	if err := registry.Validate(); err != nil {
		return nil, err
	}

	packageState.RLock()
	runtime := packageState.options
	packageState.RUnlock()

	if runtime == nil {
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
		runtime:  runtime,
		sdk: sdk.NewServer(&sdk.Implementation{
			Name:        metadata.Name,
			Title:       metadata.Title,
			Description: metadata.Description,
			Version:     metadata.Version,
		}, nil),
	}

	server.syncTools()

	server.handler = sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server.sdk },
		&sdk.StreamableHTTPOptions{Stateless: true},
	)
	return server, nil
}

// Synchronizes the SDK-visible tools with the current runtime policy.
func (s *Server) syncTools() {
	for _, tool := range s.registry {
		if s.runtime.allows(tool.Name, tool.Writes) {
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
	return func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		if !s.runtime.allows(tool.Name, tool.Writes) {
			return toolError("tool is disabled"), nil
		}

		result, err := tool.Handler(ctx, request.Params.Arguments)
		if err != nil {
			var safeErr *tools.ToolError
			if errors.As(err, &safeErr) {
				return toolError(safeErr.Message()), nil
			}
			return toolError("tool execution failed"), nil
		}

		var structured any
		if err := json.Unmarshal(result, &structured); err != nil {
			return toolError("tool returned an invalid result"), nil
		}

		return &sdk.CallToolResult{
			Content:           []sdk.Content{&sdk.TextContent{Text: string(result)}},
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
