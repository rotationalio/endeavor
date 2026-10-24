package mcp

import (
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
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

	// Initialize runtime options
	options, err := NewRuntimeOptions(appConfig.MCP.Server)
	if err != nil {
		return err
	}

	packageState.Lock()
	defer packageState.Unlock()

	packageState.options = options
	packageState.router = nil // Router is set in [Start]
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
