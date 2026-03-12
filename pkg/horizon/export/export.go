package export

import (
	"context"
	"fmt"
	"net/url"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/config"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

var storeInstance store.Store

func Initialize(store store.Store) {
	storeInstance = store
}

//============================================================================
// Export Horizon Task Config
//============================================================================

// TODO: implement an export function for the HorizonTask config that takes the task, experiment, etc. and exports it to a HorizonTask config.

//============================================================================
// Export Client
//============================================================================

// ExportClient exports any client handled by the clients package to a client config.
func ExportClient(client any) (*config.ClientConfig, error) {
	switch v := client.(type) {
	case *mcpsdk.ClientSession:
		return exportMCPClientConfig(v)
	case mcpsdk.ClientSession:
		return exportMCPClientConfig(&v)
	case inference.Client:
		return exportInferenceClient(v)
	default:
		return nil, fmt.Errorf("cannot export client: unknown type: %T", client)
	}
}

// exportInferenceClient exports the inference client to a client config.
func exportInferenceClient(client inference.Client) (*config.ClientConfig, error) {
	return client.Export()
}

// exportMCPClientConfig exports the MCP client to a client config.
func exportMCPClientConfig(client *mcpsdk.ClientSession) (*config.ClientConfig, error) {
	var (
		id          *ulid.ULID
		integration *models.Integration
		url         *url.URL
		err         error
	)

	if id = mcp.ReverseLookup(client.ID()); id == nil {
		return nil, errors.ErrSessionNotFound
	}

	if integration, err = storeInstance.RetrieveIntegration(context.Background(), *id); err != nil {
		return nil, err
	}

	if url, err = url.Parse(integration.Endpoint); err != nil {
		return nil, err
	}

	return &config.ClientConfig{
		ID:       *id,
		Type:     enum.ClientTypeMCP,
		Name:     integration.Name,
		Endpoint: *url,
	}, nil
}
