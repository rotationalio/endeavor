package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog/log"
)

// ############################################################################
// Gateway MCP Client
// NOTE: in the MCP spec the client is a singleton used to connect to many
// different MCP servers.
// ############################################################################

// Creates and returns an MCP SDK client configured as the Endeavor gateway
// client with handlers.
func newGatewayClient() *mcpsdk.Client {
	return mcpsdk.NewClient(&mcpsdk.Implementation{
		Name:    "endeavor_mcp_gateway",
		Title:   "Rotational Endeavor MCP Gateway (https://rotational.ai)",
		Version: pkg.Version(true),
	},
		&mcpsdk.ClientOptions{
			// Server message handlers
			// NOTE: the CreateMessageHandler and ElicitationHandler must be set
			// to nil to be disabled so that the server does not think we
			// actually have this client capability. We can, however, log all of
			// the remaining handler calls without causing trouble.
			// CreateMessageHandler:        createMessageHandler,
			// ElicitationHandler:          elicitationHandler,
			ToolListChangedHandler:      toolListChangedHandler,
			PromptListChangedHandler:    promptListChangedHandler,
			ResourceListChangedHandler:  resourceListChangedHandler,
			ResourceUpdatedHandler:      resourceUpdatedHandler,
			LoggingMessageHandler:       loggingMessageHandler,
			ProgressNotificationHandler: progressNotificationHandler,
			// Explicitly disable keep-alive with a zero value
			KeepAlive: 0 * time.Second,
		},
	)
}

// ############################################################################
// MCP Server Client
// NOTE: in the MCP spec the "client session" is a connection to a single MCP
// server.
// ############################################################################

// Client is a wrapper around the MCP SDK client session that contains the
// [models.Integration] that the client is connected to.
type Client struct {
	*mcpsdk.ClientSession
	Integration models.Integration
}

// Creates and returns an MCP SDK client sesison configured for the given
// [models.Integration]'s HTTP endpoint.
func NewClient(integrationID ulid.ULID) (client Client, err error) {
	var (
		txn         txn.Txn
		integration *models.Integration
		session     *mcpsdk.ClientSession
	)

	// Start a transaction
	ctx := context.Background()
	if txn, err = gw.store.Begin(ctx, store.WriteOpts); err != nil {
		return Client{}, err
	}
	defer txn.Rollback()

	// Retrieve the integration
	if integration, err = txn.RetrieveIntegration(integrationID); err != nil {
		return Client{}, err
	}

	// Create an HTTP transport
	transport := &mcpsdk.StreamableClientTransport{
		Endpoint: integration.Endpoint,
		HTTPClient: &http.Client{
			Transport:     nil, // nil -> use default
			CheckRedirect: nil, // nil -> use default
			Timeout:       30 * time.Second,
		},
	}

	// Connect to the session
	if session, err = gw.sdkClient.Connect(ctx, transport, nil); err != nil {
		return Client{}, err
	}

	// Update the integration status to connected
	integration.Status = enum.IntegrationStatusConnected
	if err = txn.UpdateIntegration(integration); err != nil {
		return Client{}, err
	}
	txn.Commit()

	return Client{
		ClientSession: session,
		Integration:   *integration,
	}, nil
}

// Closes the MCP SDK client sesison configured for the given [models.Integration]'s
// HTTP endpoint and ensures that the [models.Integration]'s status is updated
// to "disconnected".
func (c *Client) Close() (err error) {
	var (
		txn         txn.Txn
		integration *models.Integration
	)

	// Close the session and update its status if it exists
	if c.ClientSession != nil {
		c.ClientSession.Close()

		// Start a transaction
		ctx := context.Background()
		if txn, err = gw.store.Begin(ctx, store.WriteOpts); err != nil {
			return err
		}
		defer txn.Rollback()

		// Retrieve the integration
		if integration, err = txn.RetrieveIntegration(c.Integration.ID); err != nil {
			return err
		}

		// Update the integration status to disconnected
		integration.Status = enum.IntegrationStatusDisconnected
		if err = txn.UpdateIntegration(integration); err != nil {
			return err
		}

		txn.Commit()
	}

	return nil
}

// ############################################################################
// Client Request Handlers
// ############################################################################

// NOT IMPLEMENTED; this function only logs the server's request.
// func createMessageHandler(_ context.Context, request *mcpsdk.CreateMessageRequest) (*mcpsdk.CreateMessageResult, error) {
// 	logClientRequest(request, "createMessageHandler")
// 	return nil, errors.ErrHandlerNotImplemented
// }

// NOT IMPLEMENTED; this function only logs the server's request.
// func elicitationHandler(_ context.Context, request *mcpsdk.ElicitRequest) (*mcpsdk.ElicitResult, error) {
// 	logClientRequest(request, "elicitationHandler")
// 	return nil, errors.ErrHandlerNotImplemented
// }

// NOT IMPLEMENTED; this function only logs the server's request.
func toolListChangedHandler(_ context.Context, request *mcpsdk.ToolListChangedRequest) {
	logClientRequest(request, "toolListChangedHandler")
}

// NOT IMPLEMENTED; this function only logs the server's request.
func promptListChangedHandler(_ context.Context, request *mcpsdk.PromptListChangedRequest) {
	logClientRequest(request, "promptListChangedHandler")
}

// NOT IMPLEMENTED; this function only logs the server's request.
func resourceListChangedHandler(_ context.Context, request *mcpsdk.ResourceListChangedRequest) {
	logClientRequest(request, "resourceListChangedHandler")
}

// NOT IMPLEMENTED; this function only logs the server's request.
func resourceUpdatedHandler(_ context.Context, request *mcpsdk.ResourceUpdatedNotificationRequest) {
	logClientRequest(request, "resourceUpdatedHandler")
}

// Logs server logging message requests.
func loggingMessageHandler(_ context.Context, request *mcpsdk.LoggingMessageRequest) {
	// NOTE: logClientRequest effectively implements this handler since it is a
	// logging request :)
	logClientRequest(request, "loggingMessageHandler")
}

// NOT IMPLEMENTED; this function only logs the server's request.
func progressNotificationHandler(_ context.Context, request *mcpsdk.ProgressNotificationClientRequest) {
	logClientRequest(request, "progressNotificationHandler")
}

// Logs an [mcpsdk.ClientRequest] by dumping its Params field to raw JSON bytes.
func logClientRequest[P mcpsdk.Params](request *mcpsdk.ClientRequest[P], handlerName string) {
	var (
		params        []byte
		err           error
		integrationID = ulid.Zero
		sessionID     = ""
	)

	if request.Session != nil {
		sessionID = request.Session.ID()
		if gw != nil {
			integrationID, _ = gw.cache.FindKey(func(c Client) bool {
				return c.ClientSession != nil && c.ClientSession.ID() == sessionID
			})
		}
	}

	if params, err = json.Marshal(request.Params); err != nil {
		log.Debug().
			Err(err).
			Str("session_id", sessionID).
			Str("integration_id", integrationID.String()).
			Msg("error marshaling client request params to json")
		params = []byte("error marshaling client request params to json")
	}

	log.Debug().
		Str("session_id", sessionID).
		Str("integration_id", integrationID.String()).
		Str("handler_name", handlerName).
		RawJSON("params", params).
		Msg(handlerName + " called")
}
