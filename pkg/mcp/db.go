package mcp

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// MCPStore is a copy of the [store.Store] interface that only includes the methods
// needed for MCP operations.
type MCPStore interface {
	Begin(context.Context, *sql.TxOptions) (MCPTransaction, error)

	ListIntegrations(context.Context, *models.ULIDCursor) (*models.IntegrationsPage, error)
}

// MCPTransaction is a copy of the [txn.Txn] interface that only includes the methods
// needed for MCP operations.
type MCPTransaction interface {
	Commit() error
	Rollback() error

	ListIntegrations(*models.ULIDCursor) (*models.IntegrationsPage, error)
	RetrieveIntegration(ulid.ULID) (*models.Integration, error)
	UpdateIntegration(*models.Integration) error

	ListMCPTools(ulid.ULID, *models.ULIDCursor) (*models.MCPToolPage, error)
	CreateMCPTool(*models.MCPTool) error
	RetrieveMCPTool(ulid.ULID) (*models.MCPTool, error)
	UpdateMCPTool(*models.MCPTool) error
	DeleteMCPTool(ulid.ULID) error

	ListMCPPrompts(ulid.ULID, *models.ULIDCursor) (*models.MCPPromptPage, error)
	CreateMCPPrompt(*models.MCPPrompt) error
	RetrieveMCPPrompt(ulid.ULID) (*models.MCPPrompt, error)
	UpdateMCPPrompt(*models.MCPPrompt) error
	DeleteMCPPrompt(ulid.ULID) error

	ListMCPResources(ulid.ULID, *models.ULIDCursor) (*models.MCPResourcePage, error)
	CreateMCPResource(*models.MCPResource) error
	RetrieveMCPResource(ulid.ULID) (*models.MCPResource, error)
	UpdateMCPResource(*models.MCPResource) error
	DeleteMCPResource(ulid.ULID) error
}
