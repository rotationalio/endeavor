package mcp

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Dependencies supplies application services required by MCP tools. Add new tool
// dependencies here and wire them through Init when needed.
type Dependencies struct {
	// Store is the application store used by platform tools.
	Store *store.Store
	// BlobStore reads attachment content for release calls.
	BlobStore blobs.Store
	// RefreshRoutes republishes active release routes after deployment changes.
	RefreshRoutes func(context.Context) error
}

// Init reads MCP configuration once and registers its servers before requests
// are accepted. Call it once during application startup.
func Init(deps Dependencies) error {
	if deps.Store == nil {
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
		server, err := initialize(deps, cfg)
		if err != nil {
			return err
		}
		servers = append(servers, server)
	}

	if err := initializeToolMetrics(); err != nil {
		return err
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
