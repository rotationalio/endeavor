package mcp

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// Initializer builds one MCP server using the application store and startup policy.
type Initializer func(Dependencies, *serverConfig) (*Server, error)

// The list of servers exposed by this MCP package.
var initializers = []Initializer{
	newPlatformServer,
	newAPIServer,
}

// platformTools creates the named platform tool definitions.
func platformTools(deps Dependencies) tools.Registry {
	return tools.Registry{
		// General tools
		tools.StatusTool(deps.Store),

		// Agent tools
		tools.CreateAgentTool(deps.Store),
		tools.GetAgentTool(deps.Store),
		tools.ListAgentsTool(deps.Store),
		tools.UpdateAgentTool(deps.Store),

		// Model tools
		tools.ListModelsTool(deps.Store),

		// Experiment tools
		tools.CreateExperimentTool(deps.Store),
		tools.GetExperimentTool(deps.Store),
		tools.UpdateExperimentTestCasesTool(deps.Store),
		tools.RunExperimentTool(deps.Store),
		tools.CloneExperimentTool(deps.Store),
		tools.ListExperimentsTool(deps.Store),
		tools.CompareExperimentsTool(deps.Store),

		// Generation tools
		tools.GetGenerationTool(deps.Store),
		tools.ListGenerationsTool(deps.Store),

		// Task tools
		tools.GetTaskTool(deps.Store),
		tools.ListTasksTool(deps.Store),
		tools.CreateTaskTool(deps.Store),
		tools.UpdateTaskTool(deps.Store),

		// Test case tools
		tools.GetTestCaseTool(deps.Store),
		tools.ListTestCasesTool(deps.Store),
		tools.CreateTestCaseTool(deps.Store),

		// Media tools
		tools.ListMediaTool(deps.Store),

		// Release tools
		tools.ListReleasesTool(deps.Store),
		tools.GetReleaseTool(deps.Store),
		tools.CreateReleaseTool(deps.Store),
		tools.DeployReleaseTool(deps.Store, deps.RefreshRoutes),
		tools.RetireReleaseTool(deps.Store, deps.RefreshRoutes),
		tools.CallReleaseTool(deps.Store, deps.BlobStore),
	}
}

// newPlatformServer builds the MCP server that exposes named platform tools.
func newPlatformServer(deps Dependencies, cfg *serverConfig) (*Server, error) {
	registry := platformTools(deps)

	return newServer(Metadata{
		Name:        pkg.Slug,
		Title:       pkg.Title,
		Description: "Endeavor platform tools",
		Version:     pkg.Version(true),
	}, instrumentTools(registry, attribute.String("mcp.endpoint", "/mcp")), cfg)
}

// Builds the generic API server from the platform tool definitions.
func newAPIServer(deps Dependencies, cfg *serverConfig) (*Server, error) {
	available := make(tools.Registry, 0)
	for _, tool := range platformTools(deps) {
		if cfg.allows(tool.Name, tool.Behavior) {
			available = append(available, tool)
		}
	}

	return newServer(Metadata{
		Name:        pkg.Slug + "-api",
		Title:       pkg.Title + " 2-tool API",
		Description: "Endeavor tools through a generic 2-tool API interface",
		Version:     pkg.Version(true),
		Endpoint:    "api",
	}, instrumentAPITools(available), cfg)
}

// Instruments inner handlers and help while leaving dispatch itself uncounted.
func instrumentAPITools(registry tools.Registry) tools.Registry {
	endpoint := attribute.String("mcp.endpoint", "/mcp/api")
	inner := instrumentTools(registry, endpoint)
	api := tools.APITools(inner, func(ctx context.Context, tool tools.Tool, err error) {
		// Only wrapper-owned failures reach this hook; inner failures already have a span.
		attributes := toolTraceAttributes(tool, endpoint)
		ctx, span := tracer.Start(ctx, "mcp.tool.call", trace.WithAttributes(attributes...))
		defer span.End()
		recordToolFailure(ctx, err, attributes...)
	})
	api[1] = instrumentTool(api[1], endpoint)
	return api
}
