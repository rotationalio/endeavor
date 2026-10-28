package mcp

import (
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Builds the MCP server that exposes platform-level tools.
func newPlatformServer(st *store.Store) (*Server, error) {
	registry := tools.Registry{
		tools.CreateAgentTool(st),
	}

	return newServer(Metadata{
		Name:        pkg.Slug,
		Title:       pkg.Title,
		Description: "Endeavor platform tools",
		Version:     pkg.Version(true),
		Endpoint:    "",
	}, registry, packageState.options)
}
