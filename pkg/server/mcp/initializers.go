package mcp

import (
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Initializer builds one MCP server using the application store and startup policy.
type Initializer func(*store.Store, *serverConfig) (*Server, error)

// The list of servers exposed by this MCP package.
var initializers = []Initializer{
	newPlatformServer,
	newAPIServer,
}

// platformTools creates the named platform tool definitions.
func platformTools(st *store.Store) tools.Registry {
	return tools.Registry{
		tools.StatusTool(st),
		tools.CreateAgentTool(st),
		tools.ListAgentsTool(st),
		tools.UpdateAgentTool(st),
		tools.CreateExperimentTool(st),
		tools.GetExperimentTool(st),
		tools.UpdateExperimentTestCasesTool(st),
		tools.RunExperimentTool(st),
		tools.CloneExperimentTool(st),
		tools.ListExperimentsTool(st),
		tools.CompareExperimentsTool(st),
		tools.ListTasksTool(st),
		tools.CreateTaskTool(st),
		tools.UpdateTaskTool(st),
		tools.ListTestCasesTool(st),
		tools.CreateTestCaseTool(st),
	}
}

// newPlatformServer builds the MCP server that exposes named platform tools.
func newPlatformServer(st *store.Store, cfg *serverConfig) (*Server, error) {
	registry := platformTools(st)

	return newServer(Metadata{
		Name:        pkg.Slug,
		Title:       pkg.Title,
		Description: "Endeavor platform tools",
		Version:     pkg.Version(true),
	}, registry, cfg)
}

// newAPIServer builds the generic API server from the platform tool definitions.
func newAPIServer(st *store.Store, cfg *serverConfig) (*Server, error) {
	available := make(tools.Registry, 0)
	for _, tool := range platformTools(st) {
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
