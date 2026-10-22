package adapter

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/http"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/ulid"
)

// ToolClientFactory constructs authenticated MCP clients from server IDs.
type ToolClientFactory struct {
	store *store.Store
	oauth mcp.OAuthHTTPClientFactory
}

var _ mcp.ToolClientFactory = (*ToolClientFactory)(nil)

// NewToolClients constructs a client factory over integration and OAuth storage.
func NewToolClients(storage *Storage, oauthFactory mcp.OAuthHTTPClientFactory) (*ToolClientFactory, error) {
	if storage == nil || storage.store == nil {
		return nil, errors.New("MCP storage is required")
	}
	return &ToolClientFactory{store: storage.store, oauth: oauthFactory}, nil
}

// NewToolClient constructs an authenticated MCP client for the given server ID.
func (c *ToolClientFactory) NewToolClient(ctx context.Context, serverID mcp.ServerID) (mcp.ToolClient, error) {
	if serverID.IsZero() {
		return nil, errors.New("MCP server ID is required")
	}

	integration, err := c.store.RetrieveIntegration(ctx, ulid.ULID(serverID))
	if err != nil {
		return nil, fmt.Errorf("retrieve MCP integration %s: %w", serverID, err)
	}
	if integration == nil {
		return nil, mcp.ErrIntegrationNotFound
	}
	if !integration.Endpoint.Valid || integration.Endpoint.String == "" {
		return nil, fmt.Errorf("MCP integration %s has no endpoint", serverID)
	}

	httpClient := http.DefaultClient
	switch integration.AuthType {
	case auth.TypeOAuth2Client, auth.TypeOAuth2Token:
		if c.oauth == nil {
			return nil, mcp.ErrOAuthUnavailable
		}
		httpClient, err = c.oauth.HTTPClient(ctx, oauth.Owner{
			Kind: oauth.OwnerKindIntegration,
			ID:   integration.ID,
		})
		if err != nil {
			return nil, mapOAuthError(err)
		}
	}

	client, err := mcp.NewClient(ctx, mcp.ConnectionConfig{
		IntegrationID: integration.ID,
		Endpoint:      integration.Endpoint.String,
	}, httpClient)
	if err != nil {
		return nil, fmt.Errorf("create MCP client for integration %s: %w", integration.ID, err)
	}
	return mcp.NewToolClient(client), nil
}

// mapOAuthError returns the OAuth action required for a stored integration.
func mapOAuthError(err error) error {
	switch oauth.ActionFor(err) {
	case oauth.ActionRegistration:
		return mcp.ErrRegistrationRequired
	case oauth.ActionAuthorization:
		return mcp.ErrOAuthRequired
	default:
		if errors.Is(err, errors.ErrNotFound) {
			return mcp.ErrOAuthRequired
		}
		return err
	}
}
