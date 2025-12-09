package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	imerkle "go.rtnl.ai/endeavor/pkg/mcp/integrationmerkle"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

const (
	// How often to run the [RefreshControllerTask]
	RefreshControllerRunInterval = 15 * time.Minute
	// How often to refresh an [models.Integration] and related MCP capabilities
	// (such as [models.MCPTool])
	IntegrationRefreshInterval = 8 * time.Hour
)

// ############################################################################
// Refresh Controller Task
// ############################################################################

// Checks all active [models.Integration] to determine if their server data or
// capabilities (such as [models.MCPTool]) require refreshing. If so, it will
// queue an [IntegrationRefreshTask].
type RefreshControllerTask struct {
	store store.Store
	queue *radish.TaskManager
}

// Ensure RefreshControllerTask implements the [radish.Task] interface.
var _ radish.Task = (*RefreshControllerTask)(nil)

// Checks for [models.Integration] that need refreshing and queues an
// [IntegrationRefreshTask] to run if so.
func (t *RefreshControllerTask) Do(ctx context.Context) (err error) {
	log.Debug().Msg("started mcp refresh controller task")

	// If the MCP server was shutdown then exit this task immediately
	if gw == nil {
		return nil
	}

	// List the integrations
	var integrations *models.IntegrationsPage
	if integrations, err = t.store.ListIntegrations(ctx, &models.ULIDCursor{}); err != nil || integrations == nil {
		log.Error().Err(err).Msg("could not list the integrations from the store")
		return err
	}

	// If an active integration needs to be refreshed, queue an integration
	// refresh task
	for _, integration := range integrations.Integrations {
		isDisabled := integration.Status == enum.IntegrationStatusDisabled
		isRefreshable := !integration.LastRefresh.Valid || time.Now().After(integration.LastRefresh.Time.Add(IntegrationRefreshInterval))

		if !isDisabled && isRefreshable {
			if err := t.queue.Queue(
				&IntegrationRefreshTask{
					store:         gw.store,
					integrationID: integration.ID,
				},
				radish.WithRetries(3),
				radish.WithBackOff(backoff.NewExponentialBackOff()),
			); err != nil {
				log.Error().Err(err).Str("integration_id", integration.ID.String()).Msg("could not queue integration refresh task")
				return err
			}
		}
	}

	// Schedule this task to run again
	if err := t.queue.Delay(
		RefreshControllerRunInterval,
		&RefreshControllerTask{
			store: t.store,
			queue: t.queue,
		},
		radish.WithRetries(3),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		log.Error().Err(err).Msg("could not schedule next refresh controller task run")
		return err
	}

	log.Debug().Msg("completed mcp refresh controller task")
	return nil
}

// ############################################################################
// Integration Refresh Task
// ############################################################################

// Refreshes an [models.Integration] and related MCP capabilities (such as
// [models.MCPTool])
type IntegrationRefreshTask struct {
	store         store.Store
	integrationID ulid.ULID
}

// Ensure IntegrationRefreshTask implements the [radish.Task] interface.
var _ radish.Task = (*IntegrationRefreshTask)(nil)

// Refreshes the integration and it's capabilities in the store if necessary.
func (t *IntegrationRefreshTask) Do(ctx context.Context) (err error) {
	var (
		txn     txn.Txn
		session *mcpsdk.ClientSession

		// Store integration and capabilities

		integration *models.Integration
		tools       *models.MCPToolPage
		resources   *models.MCPResourcePage
		prompts     *models.MCPPromptPage

		// MCP Server integration and capabilities

		serverIntegration *models.Integration
		serverTools       []*models.MCPTool
		serverResources   []*models.MCPResource
		serverPrompts     []*models.MCPPrompt
	)

	log.Debug().Str("integration_id", t.integrationID.String()).Msg("started mcp integration refresh task")

	// Start a transaction
	if txn, err = t.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		t.logError(err, "could not begin transaction", false)
		return err
	}
	defer txn.Rollback()

	// Retrieve the integration from the store
	if integration, err = txn.RetrieveIntegration(t.integrationID); err != nil {
		t.logError(err, "could not retrieve the integration from the store", false)
		return err
	}

	// Retrieve the integration's capabilities from the store
	if tools, err = txn.ListMCPTools(t.integrationID, nil); err != nil {
		t.logError(err, "could not list mcp tools from the store", false)
		return err
	}
	integration.SetTools(tools.Tools)

	if resources, err = txn.ListMCPResources(t.integrationID, nil); err != nil {
		t.logError(err, "could not list mcp resources from the store", false)
		return err
	}
	integration.SetResources(resources.Resources)

	if prompts, err = txn.ListMCPPrompts(t.integrationID, nil); err != nil {
		t.logError(err, "could not list mcp prompts from the store", false)
		return err
	}
	integration.SetPrompts(prompts.Prompts)

	// Get a client session
	if session, err = gw.sessions.GetOrCreate(t.integrationID); err != nil {
		t.logError(err, "could not get or create client session", false)
		return err
	}

	// Session health check
	if err = session.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
		// Close/delete the old session
		session.Close()
		gw.sessions.Delete(t.integrationID)

		// Create a brand new session
		if session, err = gw.sessions.GetOrCreate(t.integrationID); err != nil {
			t.logError(err, "could not get or create client session", false)
			return err
		}

		// Session health check two
		if err = session.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
			t.logError(err, "could not ping mcp server after creating a new session", false)

			// Close/delete the session again
			session.Close()
			gw.sessions.Delete(t.integrationID)

			// Update the integration status to 'error'
			integration.Status = enum.IntegrationStatusError
			if uerr := txn.UpdateIntegration(integration); err != nil {
				t.logError(uerr, "error updating integration status", false)
			}

			return err
		}
	}

	// Create a new integration with the server details
	serverIntegration = t.createServerIntegration(session.InitializeResult(), integration)

	// Get the server's capabilities
	if serverTools, err = ListTools(integration); err != nil {
		t.logError(err, "could not list mcp server tools", false)
		return err
	}
	serverIntegration.SetTools(serverTools)

	if serverResources, err = ListResources(integration); err != nil {
		t.logError(err, "could not list mcp server resources", false)
		return err
	}
	serverIntegration.SetResources(serverResources)

	if serverPrompts, err = ListPrompts(integration); err != nil {
		t.logError(err, "could not list mcp server prompts", false)
		return err
	}
	serverIntegration.SetPrompts(serverPrompts)

	// Perform required updates using merkle tree comparisons
	storeMerkle := imerkle.New(integration)
	serverMerkle := imerkle.New(serverIntegration)

	if storeMerkle.RootHash != serverMerkle.RootHash {
		// Integration
		if storeMerkle.IntegrationHash != serverMerkle.IntegrationHash {
			if err = txn.UpdateIntegration(serverIntegration); err != nil {
				t.logError(err, "could not update an integration in the store", false)
				return err
			}
		}

		// Tools
		if storeMerkle.ToolsHash != serverMerkle.ToolsHash {
			for _, tool := range imerkle.CreateTools(storeMerkle, serverMerkle) {
				if err = txn.CreateMCPTool(tool); err != nil {
					t.logError(err, "could not create a tool in the store", false)
					return err
				}
			}

			for _, tool := range imerkle.UpdateTools(storeMerkle, serverMerkle) {
				if err = txn.UpdateMCPTool(tool); err != nil {
					t.logError(err, "could not update a tool in the store", false)
					return err
				}
			}

			for _, tool := range imerkle.DeleteTools(storeMerkle, serverMerkle) {
				if err = txn.DeleteMCPTool(tool.ID); err != nil {
					t.logError(err, "could not delete a tool in the store", false)
					return err
				}
			}
		}

		// Resources
		if storeMerkle.ResourcesHash != serverMerkle.ResourcesHash {
			for _, resource := range imerkle.CreateResources(storeMerkle, serverMerkle) {
				if err = txn.CreateMCPResource(resource); err != nil {
					t.logError(err, "could not create a resource in the store", false)
					return err
				}
			}

			for _, resource := range imerkle.UpdateResources(storeMerkle, serverMerkle) {
				if err = txn.UpdateMCPResource(resource); err != nil {
					t.logError(err, "could not update a resource in the store", false)
					return err
				}
			}

			for _, resource := range imerkle.DeleteResources(storeMerkle, serverMerkle) {
				if err = txn.DeleteMCPResource(resource.ID); err != nil {
					t.logError(err, "could not delete a resource in the store", false)
					return err
				}
			}
		}

		// Prompts
		if storeMerkle.PromptsHash != serverMerkle.PromptsHash {
			for _, prompt := range imerkle.CreatePrompts(storeMerkle, serverMerkle) {
				if err = txn.CreateMCPPrompt(prompt); err != nil {
					t.logError(err, "could not create a prompt in the store", false)
					return err
				}
			}

			for _, prompt := range imerkle.UpdatePrompts(storeMerkle, serverMerkle) {
				if err = txn.UpdateMCPPrompt(prompt); err != nil {
					t.logError(err, "could not update a prompt in the store", false)
					return err
				}
			}

			for _, prompt := range imerkle.DeletePrompts(storeMerkle, serverMerkle) {
				if err = txn.DeleteMCPPrompt(prompt.ID); err != nil {
					t.logError(err, "could not delete a prompt in the store", false)
					return err
				}
			}
		}
	}

	txn.Commit()

	log.Debug().Str("integration_id", t.integrationID.String()).Msg("completed mcp integration refresh task")
	return nil
}

// ############################################################################
// Integration Refresh Task Helpers
// ############################################################################

// Creates a new [models.Integration] by copying static data (such as the
// [models.BaseModel]) from the store integration and updating necessary fields
// with [mcpsdk.InitializeResult] values.
func (t *IntegrationRefreshTask) createServerIntegration(initResult *mcpsdk.InitializeResult, integration *models.Integration) (serverIntegration *models.Integration) {
	var (
		meta, completions, experimental, logging, serverInfo models.JSONB
		err                                                  error
	)

	// Marshal server info and capabilities JSON where needed

	if initResult.GetMeta() != nil {
		if meta, err = json.Marshal(initResult.GetMeta()); err != nil {
			// Meta isn't *that* important that this should fail with an error
			t.logError(err, "could not marshal server meta to json", true)
		}
	}

	if initResult.ServerInfo != nil {
		if serverInfo, err = json.Marshal(initResult.ServerInfo); err != nil {
			// ServerInfo isn't *that* important that this should fail with an error
			t.logError(err, "could not marshal server info to json", true)
		}
	}

	if initResult.Capabilities.Completions != nil {
		completions = models.JSONB("{}")
	}

	if initResult.Capabilities.Experimental != nil {
		experimental = models.JSONB("{}")
	}

	if initResult.Capabilities.Logging != nil {
		logging = models.JSONB("{}")
	}

	// Combine data for server integration
	serverIntegration = &models.Integration{
		BaseModel:       integration.BaseModel,
		Meta:            meta,
		Name:            integration.Name,
		Endpoint:        integration.Endpoint,
		Category:        integration.Category,
		ProtocolVersion: initResult.ProtocolVersion,
		Capabilities: &models.Capabilities{
			Completions:  completions,
			Experimental: experimental,
			Logging:      logging,
			Prompts: &models.PromptCapability{
				ListChanged: initResult.Capabilities.Prompts.ListChanged,
			},
			Resources: &models.ResourceCapability{
				ListChanged: initResult.Capabilities.Resources.ListChanged,
				Subscribe:   initResult.Capabilities.Resources.Subscribe,
			},
			Tools: &models.ToolCapability{
				ListChanged: initResult.Capabilities.Tools.ListChanged,
			},
		},
		ServerInfo:   serverInfo,
		Instructions: sql.NullString{Valid: true, String: initResult.Instructions},
		Status:       integration.Status,
		LastRefresh:  sql.NullTime{Valid: true, Time: time.Now()},
	}

	return serverIntegration
}

// Logs an error, optionally as just a warning.
func (t *IntegrationRefreshTask) logError(err error, msg string, asWarning bool) {
	if asWarning {
		log.Warn().Err(err).Str("integration_id", t.integrationID.String()).Msg("integration refresh task error: " + msg)
		return
	}
	log.Error().Err(err).Str("integration_id", t.integrationID.String()).Msg("integration refresh task error: " + msg)
}
