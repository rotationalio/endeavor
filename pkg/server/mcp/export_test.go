package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Summarizes a registered server's route and tool names for package tests.
type Registration struct {
	Route string
	Tools []tools.Name
}

// Returns the registered routes and their respective tool names for package tests.
func RegisteredServers() []Registration {
	packageState.RLock()
	defer packageState.RUnlock()

	registrations := make([]Registration, 0, len(packageState.servers))
	for _, server := range packageState.servers {
		registration := Registration{Route: server.route, Tools: make([]tools.Name, 0, len(server.registry))}
		for _, tool := range server.registry {
			registration.Tools = append(registration.Tools, tool.Name)
		}
		registrations = append(registrations, registration)
	}
	slices.SortFunc(registrations, func(left, right Registration) int {
		return strings.Compare(left.Route, right.Route)
	})
	return registrations
}

// Returns the sorted, unique tool names across registered servers for package tests.
func RegisteredTools() []tools.Name {
	set := make(map[tools.Name]struct{})
	for _, registration := range RegisteredServers() {
		for _, name := range registration.Tools {
			set[name] = struct{}{}
		}
	}
	names := make([]tools.Name, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// ResetForTest clears MCP package state for a test and restores it afterward.
func ResetForTest(t *testing.T) {
	t.Helper()
	packageState.Lock()
	oldSettings, oldServers, oldRouter := packageState.settings, packageState.servers, packageState.router
	packageState.settings, packageState.servers, packageState.router = nil, nil, nil
	packageState.Unlock()
	t.Cleanup(func() {
		packageState.Lock()
		packageState.settings, packageState.servers, packageState.router = oldSettings, oldServers, oldRouter
		packageState.Unlock()
	})
}

// ClaimsContextMiddlewareForTest exposes the claims bridge to external package tests.
func ClaimsContextMiddlewareForTest() gin.HandlerFunc { return claimsContextMiddleware }

// PlatformToolsForTest returns the named platform tools for catalog tests.
func PlatformToolsForTest(st *store.Store) tools.Registry {
	return platformTools(Dependencies{Store: st})
}

// Builds a direct or generic API server for adapter tests.
func NewServerForTest(registry, innerTools tools.Registry) (*Server, error) {
	cfg, err := newServerConfig(config.MCPServerConfig{
		Enabled: true, AllowWrites: true, AllowDestructive: true,
	})
	if err != nil {
		return nil, err
	}
	endpoint := ""
	if innerTools != nil {
		endpoint = "api"
		registry = instrumentAPITools(innerTools)
	} else {
		registry = instrumentTools(registry, attribute.String("mcp.endpoint", "/mcp"))
	}
	return newServer(Metadata{Name: "test", Version: "test", Endpoint: endpoint}, registry, cfg)
}

// Invokes one registered handler through the MCP response adapter.
func (s *Server) CallToolForTest(ctx context.Context, name tools.Name, arguments json.RawMessage) (*sdk.CallToolResult, error) {
	for _, tool := range s.registry {
		if tool.Name == name {
			handler := s.adaptHandler(tool)
			return handler(ctx, &sdk.CallToolRequest{Params: &sdk.CallToolParamsRaw{Arguments: arguments}})
		}
	}
	return nil, fmt.Errorf("test tool %q is not registered", name)
}

// Uses an isolated tracer and restores the package tracer after the test.
func UseTracerForTest(t *testing.T, provider trace.TracerProvider) {
	t.Helper()
	previous := tracer
	tracer = provider.Tracer("go.rtnl.ai/endeavor/pkg/server/mcp")
	t.Cleanup(func() { tracer = previous })
}

// Initializes metrics and restores prior instruments at cleanup.
func InitializeToolMetricsForTest(t *testing.T) error {
	t.Helper()
	toolMetrics.Lock()
	previous := struct {
		calls        metric.Int64Counter
		duration     metric.Float64Histogram
		inputLength  metric.Int64Histogram
		outputLength metric.Int64Histogram
	}{toolMetrics.calls, toolMetrics.duration, toolMetrics.inputLength, toolMetrics.outputLength}
	toolMetrics.Unlock()
	if err := initializeToolMetrics(); err != nil {
		return err
	}
	t.Cleanup(func() {
		toolMetrics.Lock()
		toolMetrics.calls = previous.calls
		toolMetrics.duration = previous.duration
		toolMetrics.inputLength = previous.inputLength
		toolMetrics.outputLength = previous.outputLength
		toolMetrics.Unlock()
	})
	return nil
}

// ServerConfigForTest exposes the immutable MCP startup policy to external tests.
type ServerConfigForTest struct {
	config *serverConfig
}

// NewServerConfigForTest builds the private startup configuration for tests.
func NewServerConfigForTest(initial config.MCPServerConfig) (*ServerConfigForTest, error) {
	cfg, err := newServerConfig(initial)
	if err != nil {
		return nil, err
	}
	return &ServerConfigForTest{config: cfg}, nil
}

// Allows reports whether startup policy permits the specified tool.
func (c *ServerConfigForTest) Allows(name tools.Name, behavior tools.Behavior) bool {
	return c.config.allows(name, behavior)
}

// Enabled reports whether the MCP transport is enabled in the test configuration.
func (c *ServerConfigForTest) Enabled() bool { return c.config.enabled }

// HandlerLoggingDisabled reports the configured handler logging setting.
func (c *ServerConfigForTest) HandlerLoggingDisabled() bool {
	return c.config.disableHandlerLogging
}
