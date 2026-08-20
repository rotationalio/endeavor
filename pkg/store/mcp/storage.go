package mcp

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Catalog Refresh
//=============================================================================

// CatalogStorage loads and atomically applies one complete MCP server catalog.
// It owns database-specific schema handling and reference checks.
type CatalogStorage interface {
	LoadCatalog(context.Context, ulid.ULID) (catalog.Snapshot, error)
	ApplyCatalog(context.Context, ulid.ULID, catalog.Plan) error
}

// Storage is the persistence boundary consumed by pkg/mcp. Implementations
// adapt the existing root store and transaction methods to these focused
// ports; the runtime never receives *store.Store and never executes SQL.
type Storage interface {
	CatalogStorage

	RetrieveIntegration(context.Context, ulid.ULID) (*models.Integration, error)
	ListIntegrations(context.Context) ([]*models.Integration, error)
	// Records the connection authentication mechanism.
	SetIntegrationAuthType(context.Context, ulid.ULID, auth.Type) error
	SetIntegrationStatus(context.Context, ulid.ULID, types.Status) error

	// LoadSelection returns the persisted tool, resource, and prompt selections
	// for exactly one experiment or release scope.
	LoadSelection(context.Context, ScopeRef) (Selection, error)
}
