package mcp

import (
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Copies startup settings into local runtime state and registers server
// definitions and tools.
func Init(st *store.Store) (err error) {
	if st == nil {
		return ErrStoreRequired
	}

	appConfig, err := config.Get()
	if err != nil {
		return errors.Fmt("mcp: load application config: %w", err)
	}

	packageState.Lock()
	defer packageState.Unlock()

	// Initialize runtime options
	if packageState.options, err = NewRuntimeOptions(appConfig.MCP.Server); err != nil {
		return err
	}

	// Router is set in [Start]
	packageState.router = nil

	// Initialize servers
	packageState.servers = nil
	for _, initFunc := range initializers {
		server, err := initFunc(st)
		if err != nil {
			return err
		}
		packageState.servers = append(packageState.servers, server)
	}

	return nil
}

// List of server initializer functions.
var initializers = []func(*store.Store) (*Server, error){
	newPlatformServer,
}

// Builds the MCP server that exposes platform-level tools.
func newPlatformServer(st *store.Store) (*Server, error) {
	registry := tools.PlatformTools(st)
	return NewServer(Metadata{
		Name:        pkg.Slug,
		Title:       pkg.Title,
		Description: "Endeavor platform tools",
		Version:     pkg.Version(true),
		Endpoint:    "",
	}, registry)
}
