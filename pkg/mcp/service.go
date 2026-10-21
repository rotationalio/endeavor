package mcp

import (
	"context"
	"encoding/json"
	stderrors "errors"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/ulid"
)

// Client is a stateless MCP SDK adapter for one integration.
type Client struct {
	integrationID ulid.ULID
	endpoint      string
	sdk           *sdk.Client
	transport     *sdk.StreamableClientTransport
}

// ConnectionConfig contains the endpoint identity required to construct a
// stateless MCP client.
type ConnectionConfig struct {
	IntegrationID ulid.ULID
	Endpoint      string
}

// ToolService loads definitions and prepares execution-local server clients.
type ToolService struct {
	store   ToolStore
	clients ToolClientFactory
}

// NewToolService constructs the tool service.
func NewToolService(store ToolStore, clients ToolClientFactory) (*ToolService, error) {
	// TODO(MCP): construct the service in Stage 2.
	return nil, stderrors.ErrUnsupported
}

// LoadTools prepares the selected tools as a set.
func (s *ToolService) LoadTools(ctx context.Context, ids []ToolID) (ToolSet, error) {
	// TODO(MCP): load definitions and bind routes in Stage 2.
	return nil, stderrors.ErrUnsupported
}

// normalizeInputSchema returns an valid object schema or the default object
// schema when the stored schema is absent.
func normalizeInputSchema(schema json.RawMessage) (json.RawMessage, error) {
	// TODO(MCP): normalize and validate schemas in Stage 2.
	return nil, stderrors.ErrUnsupported
}
