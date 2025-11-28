package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

var (
	onceHost *sync.Once
	host     *Host

	emptyJSONObj = []byte("{}")
)

// Host creates and manages MCP server connections, with one client for each
// server, and coordinates requests to and from connected MCP servers.
type Host struct {
	store store.Store

	// Integration maps (keys are the Integration.ID)

	integrations map[ulid.ULID]*models.Integration
	clients      map[ulid.ULID]*mcpsdk.Client
	sessions     map[ulid.ULID]*mcpsdk.ClientSession

	// Integration capability name to integration ID maps
	// Key format: "{integration.Name}.{tool.Name}"

	tools     map[string]ulid.ULID
	prompts   map[string]ulid.ULID
	resources map[string]ulid.ULID
}

// Initializes the MCP [Host] only once.
func InitializeOnce(store store.Store) {
	onceHost.Do(func() {
		if err := initializeHost(store); err != nil {
			log.Error().Msg("could not initialize mcp host")
		}
	})
}

func initializeHost(store store.Store) (err error) {
	host = &Host{
		store:        store,
		integrations: make(map[ulid.ULID]*models.Integration),
		clients:      make(map[ulid.ULID]*mcpsdk.Client),
		sessions:     make(map[ulid.ULID]*mcpsdk.ClientSession),
		tools:        make(map[string]ulid.ULID),
		prompts:      make(map[string]ulid.ULID),
		resources:    make(map[string]ulid.ULID),
	}

	ctx := context.Background()

	// Load integrations
	var integrations *models.IntegrationsPage
	if integrations, err = host.store.ListIntegrations(ctx, nil); err != nil {
		return errors.Join(err, errors.New("could not load mcp integrations from store"))
	}

	// Create a client for each integration
	for _, integration := range integrations.Integrations {
		if integration.Status == enum.IntegrationStatusDisabled {
			continue
		}

		// Initializing the integration...
		updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusInitializing)

		// Create client
		if host.clients[integration.ID], err = createClient(integration); err != nil {
			integrationLogger(integration).Warn().Err(err).Msg("could not create mcp client")
			updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
			continue
		}

		// Connect to client session
		var session *mcpsdk.ClientSession
		if session, err = connectClient(context.Background(), integration.ID); err != nil {
			integrationLogger(integration).Warn().Err(err).Msg("could not connect to mcp client session")
			updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
			continue
		}
		host.sessions[integration.ID] = session

		// Connected; update the integration in the store
		setIntegrationServerInfo(integration, session.InitializeResult())
		updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusConnected)

		//FIXME: make this tools processing section into a function since it's large
		// Process server tools

		// List the tools from the server
		var toolsResult *mcpsdk.ListToolsResult
		if toolsResult, err = session.ListTools(ctx, nil); err != nil {
			integrationLogger(integration).Warn().Err(err).Msg("could not list tools for mcp client session")
			updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
			session.Close()
			continue
		}

		// Create new [models.MCPTool]s
		tools := make([]*models.MCPTool, len(toolsResult.Tools))
		for _, tool := range toolsResult.Tools {
			mcptool := &models.MCPTool{
				IntegrationID: integration.ID,
				Description:   tool.Description,
				Name:          tool.Name,
				Title:         tool.Title,
				Annotations: &models.ToolAnnotations{
					DestructiveHint: *tool.Annotations.DestructiveHint,
					IdempotentHint:  tool.Annotations.IdempotentHint,
					OpenWorldHint:   *tool.Annotations.OpenWorldHint,
					ReadOnlyHint:    tool.Annotations.ReadOnlyHint,
					Title:           tool.Annotations.Title,
				},
			}

			if err = mcptool.Meta.MarshalFrom(tool.Meta); err != nil {
				integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp tool metadata")
			}
			if err = mcptool.InputSchema.MarshalFrom(tool.InputSchema); err != nil {
				integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp tool input schema")
			}
			if err = mcptool.Meta.MarshalFrom(tool.OutputSchema); err != nil {
				integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp tool output schema")
			}

			mcptool.SetIntegration(integration)
			tools = append(tools, mcptool)

			//FIXME: add this tool to the host.tools mapping with hostname.toolname as string
		}
		integration.SetTools(tools)

		// Update the tools in the store
		//FIXME: get tools from store for this integration, compare to these tools, update/create/delete as needed

		// Process server prompts
		//FIXME: do it in another function like for the tools above

		// Process server resources
		//FIXME: do it in another function like for the tools above
	}

	return nil
}

// Gracefully shuts down the [Host] by closing all currently connected sessions.
func Shutdown() {
	for _, session := range host.sessions {
		session.Close()
	}
}

// ############################################################################
// Clients
// ############################################################################

// Creates a new client from an integration.
func createClient(integration *models.Integration) (client *mcpsdk.Client, err error) {
	implementation := &mcpsdk.Implementation{
		// Name is ostensibly for "programmatic" use so we're slugifying it
		// NOTE: Per the spec, we can use [A-Z], [a-z], [0-9], period ("."),
		// dash ("-"), and underscore ("_") in the name's character set if
		// we so desire.
		Name: slugify.Slugify(integration.Name),
		// Title is for display purposes
		Title:   integration.Name,
		Version: pkg.Version(true),
	}

	options := &mcpsdk.ClientOptions{
		LoggingMessageHandler: func(ctx context.Context, request *mcpsdk.LoggingMessageRequest) {
			loggingMessageHandler(ctx, integration.ID, request)
		},
		KeepAlive: 5 * time.Minute,
	}

	client = mcpsdk.NewClient(implementation, options)

	return client, nil
}

func connectClient(ctx context.Context, integrationID ulid.ULID) (session *mcpsdk.ClientSession, err error) {
	return host.clients[integrationID].Connect(ctx, &mcpsdk.StreamableClientTransport{
		Endpoint: host.integrations[integrationID].Endpoint,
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
func CallTool(ctx context.Context, request *mcpsdk.CallToolParams) (result *mcpsdk.CallToolResult, err error) {
	// FIXME: determine which integration has this tool

	// FIXME: connect to the mcp server for the integration

	// FIXME: make tool call

	// FIXME: handle and return result

	return result, nil
}

// Handles get prompt requests from an LLM.
func GetPrompt(ctx context.Context, request *mcpsdk.GetPromptRequest) (result *mcpsdk.GetPromptResult, err error) {
	// FIXME: determine which integration has this prompt

	// FIXME: connect to the mcp server for the prompt

	// FIXME: get the prompt

	// FIXME: handle and return result

	return result, nil
}

// Handles read resource requests from an LLM.
func ReadResource(ctx context.Context, request *mcpsdk.ReadResourceRequest) (result *mcpsdk.ReadResourceResult, err error) {
	// FIXME: determine which integration has this resource

	// FIXME: connect to the mcp server for the resource

	// FIXME: read the resource

	// FIXME: handle and return result

	return result, nil
}

// ############################################################################
// Server Event Handlers
// ############################################################################

// Handles logging messages sent by a connected MCP server.
func loggingMessageHandler(_ context.Context, integrationID ulid.ULID, request *mcpsdk.LoggingMessageRequest) {
	var (
		data []byte
		err  error
	)
	if data, err = json.Marshal(request.Params.Data); err != nil {
		log.Warn().Err(err).Str("integration_id", integrationID.String()).Msg("error marshaling data to json from mcp server logging message request")
		return
	}

	integrationLogger(host.integrations[integrationID]).Info().
		Str("log_level", string(request.Params.Level)).
		Str("logger", request.Params.Logger).
		RawJSON("data", data).
		Msg("log data from an mcp server")
}

// ############################################################################
// Helpers
// ############################################################################

// Integration specific logging helper
func integrationLogger(integration *models.Integration) *zerolog.Logger {
	logger := log.With().Str("integration_id", integration.ID.String()).Str("integration_name", integration.Name).Logger()
	return &logger
}

// Helper to update an integration with a new status in the store; logs store
// errors rather than returning them.
func updateIntegrationStatusOrLog(ctx context.Context, integration *models.Integration, status enum.IntegrationStatus) {
	integration.Status = status
	if err := host.store.UpdateIntegration(ctx, integration); err != nil {
		integrationLogger(integration).Error().Err(err).Msg("could not update mcp integration status in store")
	}
}

// Sets integration server info with client connection initialization data.
func setIntegrationServerInfo(integration *models.Integration, initData *mcpsdk.InitializeResult) {
	// Server info
	if err := integration.ServerInfo.MarshalFrom(initData.ServerInfo); err != nil {
		integrationLogger(integration).Warn().Err(err).Msg("could not marshal integration server info")
	}
	integration.Instructions = sql.NullString{Valid: true, String: initData.Instructions}
	integration.ProtocolVersion = initData.ProtocolVersion

	// Server capabilities
	if initData.Capabilities.Completions != nil {
		integration.Capabilities.Completions = emptyJSONObj
	}
	if initData.Capabilities.Experimental != nil {
		integration.Capabilities.Experimental = emptyJSONObj
	}
	if initData.Capabilities.Logging != nil {
		integration.Capabilities.Logging = emptyJSONObj
	}
	integration.Capabilities.Prompts.ListChanged = initData.Capabilities.Prompts.ListChanged
	integration.Capabilities.Resources.ListChanged = initData.Capabilities.Resources.ListChanged
	integration.Capabilities.Resources.Subscribe = initData.Capabilities.Resources.Subscribe
	integration.Capabilities.Tools.ListChanged = initData.Capabilities.Tools.ListChanged
}
