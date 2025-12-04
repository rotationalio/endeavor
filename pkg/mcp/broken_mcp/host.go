package broken_mcp

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

var (
	onceHost *sync.Once
	host     *Host

	emptyJSONObj = []byte("{}")
)

// ############################################################################
// Host
// ############################################################################

// Host creates and manages MCP server connections, with one client for each
// server, and coordinates requests to and from connected MCP servers.
type Host struct {
	store store.Store

	// Integration map (keys are the Integration.ID)
	integrations map[ulid.ULID]*models.Integration
	// Client map (keys are the Integration.ID)
	clients map[ulid.ULID]*mcpsdk.Client
	// Session map (keys are the Integration.ID)
	sessions map[ulid.ULID]*mcpsdk.ClientSession

	// Integration capabilities maps:

	tools     map[capabilityKey]*models.MCPTool
	prompts   map[capabilityKey]*models.MCPPrompt
	resources map[capabilityKey]*models.MCPResource
}

// Initializes the MCP [Host] only once.
func InitializeOnce(store store.Store) {
	onceHost = &sync.Once{}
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
		tools:        make(map[capabilityKey]*models.MCPTool),
		prompts:      make(map[capabilityKey]*models.MCPPrompt),
		resources:    make(map[capabilityKey]*models.MCPResource),
	}

	ctx := context.Background()

	// Load integrations
	var integrations *models.IntegrationsPage
	if integrations, err = host.store.ListIntegrations(ctx, nil); err != nil || integrations == nil {
		return errors.Join(err, errors.New("could not load mcp integrations from store"))
	}

	// Initialize a client for each integration
	for _, integration := range integrations.Integrations {
		if ierr := host.initializeClient(ctx, integration); ierr != nil {
			err = errors.Join(err, ierr)
		}
	}

	return err
}

// Gracefully shuts down the [Host] by closing all currently connected sessions.
func Shutdown() {
	for _, session := range host.sessions {
		session.Close()
	}
}

// ############################################################################
// Host Getters
// ############################################################################

// Returns the [models.MCPTool]s that are available on the [Host] as a map. When
// referencing these tools, one should use the [capabilityKey] as the name,
// as the [MCPTool.Name] field could overlap between several different connected
// MCP servers.
func GetTools() map[capabilityKey]*models.MCPTool {
	return host.tools
}

// Returns the [models.MCPResource]s that are available on the [Host] as a map. When
// referencing these resources, one should use the [capabilityKey] as the name,
// as the [MCPResource.Name] field could overlap between several different connected
// MCP servers.
func GetResources() map[capabilityKey]*models.MCPResource {
	return host.resources
}

// Returns the [models.MCPPrompt]s that are available on the [Host] as a map. When
// referencing these prompts, one should use the [capabilityKey] as the name,
// as the [MCPPrompt.Name] field could overlap between several different connected
// MCP servers.
func GetPrompts() map[capabilityKey]*models.MCPPrompt {
	return host.prompts
}

// ############################################################################
// Clients
// ############################################################################

// Initializes an MCP client and client session.
func (h *Host) initializeClient(ctx context.Context, integration *models.Integration) (err error) {
	// If the integration is disabled, ignore it
	if integration.Status == enum.IntegrationStatusDisabled {
		return errors.ErrIntegrationDisabled
	}

	// Initializing the integration...
	h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusInitializing)

	// Create client
	h.clients[integration.ID] = mcpsdk.NewClient(
		&mcpsdk.Implementation{
			// NOTE: Per the MCP spec, we can use [A-Z], [a-z], [0-9], period ("."),
			// dash ("-"), and underscore ("_") for a 'Name' character set.
			Name:    slugify.Slugify(integration.Name),
			Title:   integration.Name,
			Version: pkg.Version(true),
		}, &mcpsdk.ClientOptions{
			LoggingMessageHandler: func(ctx context.Context, request *mcpsdk.LoggingMessageRequest) {
				h.loggingMessageHandler(ctx, integration.ID, request)
			},
			KeepAlive: 5 * time.Minute,
		})

	// Connect to client session
	if h.sessions[integration.ID], err = host.clients[integration.ID].Connect(
		ctx,
		&mcpsdk.StreamableClientTransport{
			Endpoint: host.integrations[integration.ID].Endpoint,
			HTTPClient: &http.Client{
				Transport:     nil,
				CheckRedirect: nil,
				Timeout:       30 * time.Second,
			},
		},
		nil); err != nil {
		h.integrationLogger(integration).Warn().Err(err).Msg("could not connect to mcp client session")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		return errors.ErrClientSession
	}

	// Connected; update the integration in the store
	h.setIntegrationServerInfo(integration, h.sessions[integration.ID].InitializeResult())
	h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusConnected)

	// Sync server capabilities with the store
	h.syncTools(ctx, integration.ID)
	h.syncResources(ctx, integration.ID)
	h.syncPrompts(ctx, integration.ID)

	return nil
}

// ############################################################################
// Server Capability Handlers
// ############################################################################

// Handles tool call requests from an LLM. The result may have the shortened
// tool name rather than the [capabilityKey] tool name that is used for
// diambiguation.
func CallTool(ctx context.Context, request *mcpsdk.CallToolParams) (result *mcpsdk.CallToolResult, err error) {
	var (
		tool        *models.MCPTool
		session     *mcpsdk.ClientSession
		integration *models.Integration
		ok          bool
	)

	// Get the tool
	if tool, ok = host.tools[capabilityKey(request.Name)]; !ok {
		return nil, errors.Join(errors.ErrCapabilityNotFound, fmt.Errorf("mcp tool not found: %s", request.Name))
	}

	// Get the client session
	if session, ok = host.sessions[tool.IntegrationID]; !ok {
		// Try to initialize a client fully again with the integration
		// attached to the tool; this will ensure it's connected
		if integration, err = tool.Integration(); err != nil {
			return nil, errors.Join(errors.ErrClientSession, err)
		}
		if err = host.initializeClient(ctx, integration); err != nil {
			return nil, errors.Join(errors.ErrClientSession, err)
		}

		// See if the session is there now; fully fail this time if not
		if session, ok = host.sessions[tool.IntegrationID]; !ok {
			return nil, errors.ErrClientSession
		}
	}

	// Make the tool call, using the name that this MCP server knows
	request.Name = tool.Name
	if result, err = session.CallTool(ctx, request); err != nil {
		return nil, errors.Join(errors.ErrServerCapability, err)
	}

	return result, nil
}

// Handles get prompt requests from an LLM. The result may have the shortened
// prompt name rather than the [capabilityKey] prompt name that is used for
// diambiguation.
func GetPrompt(ctx context.Context, request *mcpsdk.GetPromptParams) (result *mcpsdk.GetPromptResult, err error) {
	var (
		prompt      *models.MCPPrompt
		session     *mcpsdk.ClientSession
		integration *models.Integration
		ok          bool
	)

	// Get the prompt
	if prompt, ok = host.prompts[capabilityKey(request.Name)]; !ok {
		return nil, errors.Join(errors.ErrCapabilityNotFound, fmt.Errorf("mcp prompt not found: %s", request.Name))
	}

	// Get the client session
	if session, ok = host.sessions[prompt.IntegrationID]; !ok {
		// Try to initialize a client fully again with the integration
		// attached to the prompt; this will ensure it's connected
		if integration, err = prompt.Integration(); err != nil {
			return nil, errors.Join(errors.ErrClientSession, err)
		}
		if err = host.initializeClient(ctx, integration); err != nil {
			return nil, errors.Join(errors.ErrClientSession, err)
		}

		// See if the session is there now; fully fail this time if not
		if session, ok = host.sessions[prompt.IntegrationID]; !ok {
			return nil, errors.ErrClientSession
		}
	}

	// Get the prompt, using the name that this MCP server knows
	request.Name = prompt.Name
	if result, err = session.GetPrompt(ctx, request); err != nil {
		return nil, errors.Join(errors.ErrServerCapability, err)
	}

	return result, nil
}

// Handles read resource requests from an LLM.
func ReadResource(ctx context.Context, resourceName capabilityKey, request *mcpsdk.ReadResourceParams) (result *mcpsdk.ReadResourceResult, err error) {
	var (
		resource    *models.MCPResource
		session     *mcpsdk.ClientSession
		integration *models.Integration
		ok          bool
	)

	// Get the resource
	if resource, ok = host.resources[resourceName]; !ok {
		return nil, errors.Join(errors.ErrCapabilityNotFound, fmt.Errorf("mcp resource not found: %s", request.URI))
	}

	// Get the client session
	if session, ok = host.sessions[resource.IntegrationID]; !ok {
		// Try to initialize a client fully again with the integration
		// attached to the resource; this will ensure it's connected
		if integration, err = resource.Integration(); err != nil {
			return nil, errors.Join(errors.ErrClientSession, err)
		}
		if err = host.initializeClient(ctx, integration); err != nil {
			return nil, errors.Join(errors.ErrClientSession, err)
		}

		// See if the session is there now; fully fail this time if not
		if session, ok = host.sessions[resource.IntegrationID]; !ok {
			return nil, errors.ErrClientSession
		}
	}

	// Get the resource
	if result, err = session.ReadResource(ctx, request); err != nil {
		return nil, errors.Join(errors.ErrServerCapability, err)
	}

	return result, nil
}

// ############################################################################
// Server Capability Syncing
// ############################################################################

// Syncs the tools from the integration's server with the store.
func (h *Host) syncTools(ctx context.Context, integrationID ulid.ULID) {
	var err error

	integration := h.integrations[integrationID]
	session := h.sessions[integrationID]

	// List the tools from the server
	var toolsResult *mcpsdk.ListToolsResult
	if toolsResult, err = session.ListTools(ctx, nil); err != nil {
		h.integrationLogger(integration).Warn().Err(err).Msg("could not list tools for mcp client session")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}

	// Create new [models.MCPTool]s
	tools := make([]*models.MCPTool, 0, len(toolsResult.Tools))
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
			h.integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp tool metadata")
		}
		if err = mcptool.InputSchema.MarshalFrom(tool.InputSchema); err != nil {
			h.integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp tool input schema")
		}
		if err = mcptool.OutputSchema.MarshalFrom(tool.OutputSchema); err != nil {
			h.integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp tool output schema")
		}

		mcptool.SetIntegration(integration)
		tools = append(tools, mcptool)

		h.tools[getCapabilityKey(integration, mcptool.Name)] = mcptool
	}

	// Add the tools to the integration
	nameCmp := func(a, b *models.MCPTool) int {
		return cmp.Compare(a.Name, b.Name)
	}
	slices.SortFunc(tools, nameCmp)
	integration.SetTools(tools)

	// Start a read/write transaction
	var txn txn.Txn
	if txn, err = h.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not start store transaction")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}
	defer txn.Rollback()

	// List the integration's current tools in the store
	var page *models.MCPToolPage
	if page, err = txn.ListMCPTools(integrationID, nil); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not list mcp tools from store")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}
	storeTools := page.Tools
	slices.SortFunc(storeTools, nameCmp)

	// Determine which integration tools should be created/updated/deleted.
	//
	// We only need to go through each list once with this algorithm. First, we
	// sort the two lists (was performed earlier). Then we iterate through the
	// tools from the store while keeping track of our place in the tools from
	// the server with the currTool index. We will compare the two tools in each
	// cycle by name. If the store tool is alphabetically less than the server
	// tool, then we know that that tool name cannot exist on the server tools
	// list, so we delete the store tool without incrementing the currTool
	// index. If the tool names match, we update the tool details in the store
	// and increment the currTool index. If the store tool is alphabetically
	// greater than the server tool, then we know that the tool name cannot
	// exist in the store so we create a new tool in the store and increment the
	// currTool index. Once we have processed all of the server tools (when the
	// currTool index is larger than the number of server tools), we know the
	// remaining store tools are to be deleted because they didn't match any
	// server tools.
	currTool := 0
	for _, storeTool := range storeTools {
		if len(tools) < currTool {
			// We have processed all of the tools listed from the server, so the
			// remaining store tools are to be deleted.
			if err = txn.DeleteMCPTool(storeTool.ID); err != nil {
				h.integrationLogger(integration).Error().Err(err).Msg("could not delete mcp tool from the store")
			}
			continue
		}

		// NOTE: the tool and storeTool slices must be sorted by Name for
		// this algorithm.
		serverTool := tools[currTool]
		switch nameCmp(storeTool, serverTool) {
		case -1:
			// storeTool.Name is alphabetically less than serverTool.Name which
			// means we need to delete this tool from the store since there
			// is no longer a tool with this name on the server.
			if err = txn.DeleteMCPTool(storeTool.ID); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("tool_name", storeTool.Name).Msg("could not delete mcp tool from the store")
			}
			// Do not increment currTool
		case 0:
			// The tools have the same name, so update details in the store
			// by assigning it's ID and Created timestamp to the new tool.
			serverTool.ID = storeTool.ID
			serverTool.Created = storeTool.Created
			if err = txn.UpdateMCPTool(serverTool); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("tool_name", serverTool.Name).Msg("could not update mcp tool in the store")
			}
			currTool += 1
		case 1:
			// storeTool.Name is alphabetically greater than serverTool.Name
			// which means we need to create this tool in the store.
			if err = txn.CreateMCPTool(serverTool); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("tool_name", serverTool.Name).Msg("could not create mcp tool in the store")
			}
			currTool += 1
		}
	}

	txn.Commit()
}

// Syncs the resources from the integration's server with the store.
func (h *Host) syncResources(ctx context.Context, integrationID ulid.ULID) {
	var err error

	integration := h.integrations[integrationID]
	session := h.sessions[integrationID]

	// List the resourcess from the server
	var resourcesResult *mcpsdk.ListResourcesResult
	if resourcesResult, err = session.ListResources(ctx, nil); err != nil {
		h.integrationLogger(integration).Warn().Err(err).Msg("could not list resources for mcp client session")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}

	// Create new [models.MCPResource]s
	resources := make([]*models.MCPResource, 0, len(resourcesResult.Resources))
	for _, res := range resourcesResult.Resources {
		mcpresource := &models.MCPResource{
			IntegrationID: integration.ID,
			Description:   res.Description,
			MimeType:      res.MIMEType,
			Name:          res.Name,
			Size:          res.Size,
			Title:         res.Title,
			URI:           res.URI,
			Annotations: &models.Annotations{
				Audience:     make([]models.Role, 0, len(res.Annotations.Audience)),
				LastModified: res.Annotations.LastModified,
				Priority:     res.Annotations.Priority,
			},
		}

		if err = mcpresource.Meta.MarshalFrom(res.Meta); err != nil {
			h.integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp resource metadata")
		}
		for _, aud := range res.Annotations.Audience {
			mcpresource.Annotations.Audience = append(mcpresource.Annotations.Audience, models.Role(aud))
		}

		mcpresource.SetIntegration(integration)
		resources = append(resources, mcpresource)

		h.resources[getCapabilityKey(integration, mcpresource.Name)] = mcpresource
	}

	// Add the resources to the integration
	nameCmp := func(a, b *models.MCPResource) int {
		return cmp.Compare(a.Name, b.Name)
	}
	slices.SortFunc(resources, nameCmp)
	integration.SetResources(resources)

	// Start a read/write transaction
	var txn txn.Txn
	if txn, err = h.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not start store transaction")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}
	defer txn.Rollback()

	// List the integration's current resources in the store
	var page *models.MCPResourcePage
	if page, err = txn.ListMCPResources(integrationID, nil); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not list mcp resources from store")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}
	storeResources := page.Resources
	slices.SortFunc(storeResources, nameCmp)

	// Determine which integration resources should be created/updated/deleted.
	//
	// (see algorithm explanation in the [syncTools] function above this one)
	currRes := 0
	for _, storeRes := range storeResources {
		if len(resources) < currRes {
			// We have processed all of the resources listed from the server, so
			// the remaining store resources are to be deleted.
			if err = txn.DeleteMCPResource(storeRes.ID); err != nil {
				h.integrationLogger(integration).Error().Err(err).Msg("could not delete mcp resource from the store")
			}
			continue
		}

		// NOTE: the resources and storeResources slices must be sorted by Name
		// for this algorithm.
		serverRes := resources[currRes]
		switch nameCmp(storeRes, serverRes) {
		case -1:
			// storeRes.Name is alphabetically less than serverRes.Name which
			// means we need to delete this resource from the store since there
			// is no longer a resource with this name on the server.
			if err = txn.DeleteMCPResource(storeRes.ID); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("resource_name", storeRes.Name).Msg("could not delete mcp resource from the store")
			}
			// Do not increment currRes
		case 0:
			// The resources have the same name, so update details in the store
			// by assigning it's ID and Created timestamp to the new resource.
			serverRes.ID = storeRes.ID
			serverRes.Created = storeRes.Created
			if err = txn.UpdateMCPResource(serverRes); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("resource_name", serverRes.Name).Msg("could not update mcp resource in the store")
			}
			currRes += 1
		case 1:
			// storeRes.Name is alphabetically greater than serverRes.Name which
			// means we need to create this resource in the store.
			if err = txn.CreateMCPResource(serverRes); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("resource_name", serverRes.Name).Msg("could not create mcp resource in the store")
			}
			currRes += 1
		}
	}

	txn.Commit()
}

// Syncs the prompts from the integration's server with the store.
func (h *Host) syncPrompts(ctx context.Context, integrationID ulid.ULID) {
	var err error

	integration := h.integrations[integrationID]
	session := h.sessions[integrationID]

	// List the prompts from the server
	var promptsResult *mcpsdk.ListPromptsResult
	if promptsResult, err = session.ListPrompts(ctx, nil); err != nil {
		h.integrationLogger(integration).Warn().Err(err).Msg("could not list prompts for mcp client session")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}

	// Create new [models.MCPPrompt]s
	prompts := make([]*models.MCPPrompt, 0, len(promptsResult.Prompts))
	for _, prompt := range promptsResult.Prompts {
		mcpprompt := &models.MCPPrompt{
			IntegrationID: integration.ID,
			Name:          prompt.Name,
			Title:         prompt.Title,
			Description:   prompt.Description,
			Arguments:     models.PromptArguments{},
		}

		if err = mcpprompt.Meta.MarshalFrom(prompt.Meta); err != nil {
			h.integrationLogger(integration).Warn().Err(err).Msg("could not marshal mcp prompt metadata")
		}
		for _, arg := range prompt.Arguments {
			mcpprompt.Arguments = append(mcpprompt.Arguments, models.PromptArgument{
				Description: arg.Description,
				Name:        arg.Name,
				Required:    arg.Required,
				Title:       arg.Title,
			})
		}

		mcpprompt.SetIntegration(integration)
		prompts = append(prompts, mcpprompt)

		h.prompts[getCapabilityKey(integration, mcpprompt.Name)] = mcpprompt
	}

	// Add the prompts to the integration
	nameCmp := func(a, b *models.MCPPrompt) int {
		return cmp.Compare(a.Name, b.Name)
	}
	slices.SortFunc(prompts, nameCmp)
	integration.SetPrompts(prompts)

	// Start a read/write transaction
	var txn txn.Txn
	if txn, err = h.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not start store transaction")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}
	defer txn.Rollback()

	// List the integration's current prompts in the store
	var page *models.MCPPromptPage
	if page, err = txn.ListMCPPrompts(integrationID, nil); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not list mcp prompts from store")
		h.updateIntegrationStatusOrLog(ctx, integration, enum.IntegrationStatusError)
		session.Close() // can't recover from this error right now
		return
	}
	storePrompts := page.Prompts
	slices.SortFunc(storePrompts, nameCmp)

	// Determine which integration prompts should be created/updated/deleted.
	//
	// (see algorithm explanation in the [syncTools] function above this one)
	currRes := 0
	for _, storePrompt := range storePrompts {
		if len(prompts) < currRes {
			// We have processed all of the prompts listed from the server, so
			// the remaining store prompts are to be deleted.
			if err = txn.DeleteMCPPrompt(storePrompt.ID); err != nil {
				h.integrationLogger(integration).Error().Err(err).Msg("could not delete mcp prompt from the store")
			}
			continue
		}

		// NOTE: the prompts and storePrompts slices must be sorted by Name
		// for this algorithm.
		serverPrompt := prompts[currRes]
		switch nameCmp(storePrompt, serverPrompt) {
		case -1:
			// storePrompt.Name is alphabetically less than serverPrompt.Name
			// which means we need to delete this prompt from the store since
			// there is no longer a prompt with this name on the server.
			if err = txn.DeleteMCPPrompt(storePrompt.ID); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("prompt_name", storePrompt.Name).Msg("could not delete mcp prompt from the store")
			}
			// Do not increment currPrompt
		case 0:
			// The prompts have the same name, so update details in the store
			// by assigning it's ID and Created timestamp to the new prompt.
			serverPrompt.ID = storePrompt.ID
			serverPrompt.Created = storePrompt.Created
			if err = txn.UpdateMCPPrompt(serverPrompt); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("prompt_name", serverPrompt.Name).Msg("could not update mcp prompt in the store")
			}
			currRes += 1
		case 1:
			// storeRes.Name is alphabetically greater than serverRes.Name which
			// means we need to create this prompt in the store.
			if err = txn.CreateMCPPrompt(serverPrompt); err != nil {
				h.integrationLogger(integration).Warn().Err(err).Str("prompt_name", serverPrompt.Name).Msg("could not create mcp prompt in the store")
			}
			currRes += 1
		}
	}

	txn.Commit()
}

// ############################################################################
// Server Event Handlers
// ############################################################################

// Handles logging messages sent by a connected MCP server.
func (h *Host) loggingMessageHandler(_ context.Context, integrationID ulid.ULID, request *mcpsdk.LoggingMessageRequest) {
	var (
		data []byte
		err  error
	)
	if data, err = json.Marshal(request.Params.Data); err != nil {
		log.Warn().Err(err).Str("integration_id", integrationID.String()).Msg("error marshaling data to json from mcp server logging message request")
		return
	}

	h.integrationLogger(h.integrations[integrationID]).Info().
		Str("log_level", string(request.Params.Level)).
		Str("logger", request.Params.Logger).
		RawJSON("data", data).
		Msg("log data from an mcp server")
}

// ############################################################################
// Integration Helpers
// ############################################################################

// Integration specific logging helper
func (h *Host) integrationLogger(integration *models.Integration) *zerolog.Logger {
	logger := log.With().Str("integration_id", integration.ID.String()).Str("integration_name", integration.Name).Logger()
	return &logger
}

// Helper to update an integration with a new status in the store; logs store
// errors rather than returning them.
func (h *Host) updateIntegrationStatusOrLog(ctx context.Context, integration *models.Integration, status enum.IntegrationStatus) {
	integration.Status = status
	if err := h.store.UpdateIntegration(ctx, integration); err != nil {
		h.integrationLogger(integration).Error().Err(err).Msg("could not update mcp integration status in store")
	}
}

// Sets integration server info with client connection initialization data.
func (h *Host) setIntegrationServerInfo(integration *models.Integration, initData *mcpsdk.InitializeResult) {
	// Server info
	if err := integration.ServerInfo.MarshalFrom(initData.ServerInfo); err != nil {
		h.integrationLogger(integration).Warn().Err(err).Msg("could not marshal integration server info")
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

// ############################################################################
// Capability Key
//
// NOTE: Because two or more different servers capabilities, such as tools, may
// have the same names, we use CapabilityKey as the index into a map of all of
// the connected MCP server capabilities on the MCP host.
// ############################################################################

type capabilityKey string

// Returns a key to be used in the [Host] maps for the server capabilities. To
// get the capability name back from this key please use getCapabilityName().
func getCapabilityKey(integration *models.Integration, capabilityName string) capabilityKey {
	return capabilityKey(integration.Name + "." + capabilityName)
}

// Returns the capability name from a [capabilityKey] string created with
// getCapabilityKey(). Will return an invalid capability name if the wrong
// [models.Integration] is provided.
func getCapabilityName(integration *models.Integration, capabilityKey capabilityKey) (name string) {
	return string(capabilityKey[len(integration.Name)+1:])
}
