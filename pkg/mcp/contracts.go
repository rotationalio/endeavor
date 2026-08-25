package mcp

import (
	"context"
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/ulid"
)

//=================================
// Tool Provider
//=================================

// SelectedTool is one active, persisted tool selected for execution.
type SelectedTool struct {
	ID            ulid.ULID
	IntegrationID ulid.ULID
	MCPName       string
	Description   string
	InputSchema   json.RawMessage
	OutputSchema  json.RawMessage
}

// toolRoute prevents collisions when integrations expose the same MCP tool
// name. Name is model-facing; MCPName is sent to the remote server.
type toolRoute struct {
	CapabilityID  ulid.ULID
	IntegrationID ulid.ULID
	Name          string
	MCPName       string
}

// ToolProvider is the concrete MCP implementation of Horizon's provider
// contract. It is the only MCP type exposed to Horizon.
type ToolProvider struct {
	clients     map[ulid.ULID]*Client
	definitions []capabilities.ToolDefinition
	routes      map[string]toolRoute
}

var _ capabilities.ToolsProvider = (*ToolProvider)(nil)

//=================================
// Client and Connection
//=================================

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

//=================================
// Capability Resolution
//=================================

// Identifies the source of the capability selection. Exactly one of experiment,
// release, or explicit task capability selection may be provided.
type ProviderScope struct {
	ExperimentID ulid.NullULID
	ReleaseID    ulid.NullULID
	Capabilities *store.CapabilityIDs
}

// Factory for providers of capabilities.
type CapabilitiesFactory interface {
	ResolveProvider(context.Context, ProviderScope) (capabilities.Provider, error)
}
