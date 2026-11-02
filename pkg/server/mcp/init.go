package mcp

import (
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Init reads MCP configuration once and registers its servers before requests
// are accepted. Call it once during application startup.
func Init(st *store.Store) error {
	if st == nil {
		return ErrStoreRequired
	}

	appConfig, err := config.Get()
	if err != nil {
		return errors.Fmt("mcp: load application config: %w", err)
	}
	cfg, err := newServerConfig(appConfig.MCP.Server)
	if err != nil {
		return err
	}

	servers := make([]*Server, 0, len(initializers))
	for _, initialize := range initializers {
		server, err := initialize(st, cfg)
		if err != nil {
			return err
		}
		servers = append(servers, server)
	}

	packageState.Lock()
	defer packageState.Unlock()

	if packageState.settings != nil {
		return ErrAlreadyInitialized
	}
	packageState.settings = cfg
	packageState.servers = servers
	packageState.router = nil
	return nil
}
