package adapter

import (
	"context"
	stderrors "errors"

	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
)

// ToolClientFactory constructs authenticated MCP clients from server IDs.
type ToolClientFactory struct {
	store *store.Store
	oauth mcp.OAuthHTTPClientFactory
}

var _ mcp.ToolClientFactory = (*ToolClientFactory)(nil)

func NewToolClients(storage *Storage, oauthFactory mcp.OAuthHTTPClientFactory) (*ToolClientFactory, error) {
	// TODO(MCP): validate and retain the adapter dependencies in Stage 2.
	return nil, stderrors.ErrUnsupported
}

// NewToolClient constructs an authenticated MCP client for the given server ID.
func (c *ToolClientFactory) NewToolClient(ctx context.Context, serverID mcp.ServerID) (mcp.ToolClient, error) {
	// TODO(MCP): resolve the integration and OAuth client in Stage 2.
	return nil, stderrors.ErrUnsupported
}
