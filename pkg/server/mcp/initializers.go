package mcp

import (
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
		tools.StatusTool(deps.Store),
		tools.CreateAgentTool(deps.Store),
		tools.GetAgentTool(deps.Store),
		tools.ListAgentsTool(deps.Store),
		tools.UpdateAgentTool(deps.Store),
		tools.CreateExperimentTool(deps.Store),
		tools.GetExperimentTool(deps.Store),
		tools.UpdateExperimentTestCasesTool(deps.Store),
		tools.RunExperimentTool(deps.Store),
		tools.CloneExperimentTool(deps.Store),
		tools.ListExperimentsTool(deps.Store),
		tools.CompareExperimentsTool(deps.Store),
		tools.GetTaskTool(deps.Store),
		tools.ListTasksTool(deps.Store),
		tools.CreateTaskTool(deps.Store),
		tools.UpdateTaskTool(deps.Store),
		tools.GetTestCaseTool(deps.Store),
		tools.ListTestCasesTool(deps.Store),
		tools.CreateTestCaseTool(deps.Store),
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
	}, registry, cfg)
}

// newAPIServer builds the generic API server from the platform tool definitions.
func newAPIServer(deps Dependencies, cfg *serverConfig) (*Server, error) {
	available := make(tools.Registry, 0)
	for _, tool := range platformTools(deps) {
		if cfg.allows(tool.Name, tool.Behavior) {
			available = append(available, tool)
		}
	}

	return newServer(Metadata{
		Name:        pkg.Slug + "-api",
		Title:       pkg.Title + " API",
		Description: "Endeavor tools through a generic API interface",
		Version:     pkg.Version(true),
		Endpoint:    "api",
	}, tools.APITools(available), cfg)
}
