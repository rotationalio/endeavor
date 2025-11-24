package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// Host creates and manages MCP server connections, with one client for each
// server, and coordinates requests to and from connected MCP servers.
type Host struct {
	store store.Store

	// Integration.ID -> Integration
	integrations map[ulid.ULID]*models.Integration
	// Integration.ID -> Client
	clients map[ulid.ULID]*mcpsdk.Client

	// Map server capabilities by name (see [MakeServerCapabilityKey])
	tools     map[string]ulid.ULID
	prompts   map[string]ulid.ULID
	resources map[string]ulid.ULID
	// TODO: implement resource templates model
}

// Creates a new MCP [Host].
func New(store store.Store) (host *Host) {
	// Init host
	host = &Host{
		store:        store,
		integrations: make(map[ulid.ULID]*models.Integration),
		clients:      make(map[ulid.ULID]*mcpsdk.Client),
		tools:        make(map[string]ulid.ULID),
		prompts:      make(map[string]ulid.ULID),
		resources:    make(map[string]ulid.ULID),
	}

	// Load integrations
	integrations := []*models.Integration{} // FIXME: load from store

	// Create a client for each integration
	//FIXME disabled ones
	for _, integration := range integrations {
		var (
			session *mcpsdk.ClientSession
			err     error
		)

		host.integrations[integration.ID] = integration

		if host.clients[integration.ID], err = host.CreateClient(integration); err != nil {
			//FIXME: error logging
			continue
		}

		if session, err = host.connectClient(context.Background(), integration.ID); err != nil {
			//FIXME: error logging
			continue
		}
		defer session.Close()

		// FIXME: update the integration with the server capabilities and save to store (make a sync function)

		// FIXME: map the server capabilities to the capabilities caches on the Host using MakeServerCapabilityKey
	}

	return host
}

// Returns a key for a server capability that is namespaced to that server.
func (h *Host) MakeServerCapabilityKey(serverName, capabilityName string) string {
	return serverName + "-" + capabilityName
}

// ############################################################################
// Clients
// ############################################################################

// Creates a new client from an integration.
func (h *Host) CreateClient(integration *models.Integration) (client *mcpsdk.Client, err error) {
	implementation := &mcpsdk.Implementation{
		// Name is ostensibly for "programmatic" use so we're slugifying it
		//
		// NOTE: Per the spec, we can use [A-Z], [a-z], [0-9], period ("."),
		// dash ("-"), and underscore ("_") in the name's character set if
		// we so desire.
		Name: slugify.Slugify(integration.Name),
		// Title is for display purposes
		Title:   integration.Name,
		Version: pkg.Version(true),
	}

	// Not using these handlers at this time:
	// 	* ElicitationHandler
	// 	* ToolListChangedHandler
	// 	* PromptListChangedHandler
	// 	* ResourceListChangedHandler
	// 	* ResourceUpdatedHandler
	// 	* ProgressNotificationHandler
	options := &mcpsdk.ClientOptions{
		//FIXME: remove this
		CreateMessageHandler: func(ctx context.Context, request *mcpsdk.CreateMessageRequest) (*mcpsdk.CreateMessageResult, error) {
			return h.CreateMessageHandler(ctx, integration.ID, request)
		},
		LoggingMessageHandler: func(ctx context.Context, request *mcpsdk.LoggingMessageRequest) {
			h.LoggingMessageHandler(ctx, integration.ID, request)
		},
	}

	client = mcpsdk.NewClient(implementation, options)

	return client, nil
}

func (h *Host) connectClient(ctx context.Context, integrationID ulid.ULID) (session *mcpsdk.ClientSession, err error) {
	return h.clients[integrationID].Connect(ctx, &mcpsdk.StreamableClientTransport{
		Endpoint: h.integrations[integrationID].Endpoint,
		HTTPClient: &http.Client{
			Transport:     nil,
			CheckRedirect: nil,
			Timeout:       30 * time.Second,
		},
	}, nil)
}

// ############################################################################
// Server Capability Handlers
// ############################################################################

// Handles tool call requests from an LLM.
func (h *Host) CallTool(ctx context.Context, request *mcpsdk.CallToolParams) (result *mcpsdk.CallToolResult, err error) {
	// FIXME: determine which integration has this tool

	// FIXME: connect to the mcp server for the integration

	// FIXME: make tool call

	// FIXME: handle results

	return result, nil
}

// FIXME: get prompt

// FIXME: get resource

// ############################################################################
// Server Event Handlers
// ############################################################################

// Handles sampling requests (requests to the client's LLM) from a connected
// MCP server.
func (h *Host) CreateMessageHandler(ctx context.Context, integrationID ulid.ULID, request *mcpsdk.CreateMessageRequest) (result *mcpsdk.CreateMessageResult, err error) {
	// FIXME sampling request to the LLM

	return result, nil
}

// Handles logging messages sent by a connected MCP server.
func (h *Host) LoggingMessageHandler(ctx context.Context, integrationID ulid.ULID, request *mcpsdk.LoggingMessageRequest) {
	var (
		data []byte
		err  error
	)
	if data, err = json.Marshal(request.Params.Data); err != nil {
		log.Error().Err(err).Str("integration_id", integrationID.String()).Msg("error marshaling data to json from mcp server logging message request")
		return
	}

	log.Info().
		Str("integration_id", integrationID.String()).
		Str("integration_name", h.integrations[integrationID].Name).
		Str("log_level", string(request.Params.Level)).
		Str("logger", request.Params.Logger).
		RawJSON("data", data).
		Msg("log data from an mcp server")
}
