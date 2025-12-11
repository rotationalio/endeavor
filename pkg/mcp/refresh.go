package mcp

import (
	"bytes"
	"context"
	"database/sql"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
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

	// Get an MCP client session
	// NOTE: this ensures that the integration is marked as "connected" before
	// we start our transaction below
	if session, err = gw.sessions.GetOrCreate(t.integrationID); err != nil {
		t.logError(err, "could not get or create client session", false)
		return err
	}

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
			if uerr := txn.UpdateIntegration(integration); uerr != nil {
				t.logError(uerr, "error updating integration status", false)
			}

			return err
		}
	}

	// Create a the server integration copy
	if serverIntegration, err = integration.CopyFromInit(session.InitializeResult()); err != nil {
		t.logError(err, "could not copy mcp integration with new server data", false)
		return err
	}

	// Get the server's capabilities
	if serverTools, err = ListTools(serverIntegration); err != nil {
		if !errors.Is(err, errors.ErrServerNotCapable) {
			t.logError(err, "could not list mcp server tools", false)
			return err
		}
	}
	serverIntegration.SetTools(serverTools)

	if serverResources, err = ListResources(serverIntegration); err != nil {
		if !errors.Is(err, errors.ErrServerNotCapable) {
			t.logError(err, "could not list mcp server resources", false)
			return err
		}
	}
	serverIntegration.SetResources(serverResources)

	if serverPrompts, err = ListPrompts(serverIntegration); err != nil {
		if !errors.Is(err, errors.ErrServerNotCapable) {
			t.logError(err, "could not list mcp server prompts", false)
			return err
		}
	}
	serverIntegration.SetPrompts(serverPrompts)

	// Perform required updates using merkle tree comparisons
	if err = t.doMerkleUpdates(txn, integration, serverIntegration); err != nil {
		t.logError(err, "could not perform required comparisons and updates", false)
		return err
	}

	txn.Commit()

	log.Debug().Str("integration_id", t.integrationID.String()).Msg("completed mcp integration refresh task")
	return nil
}

// ############################################################################
// Integration Refresh Task Helpers
// ############################################################################

// Compares the two integrations and performs required updates using the transaction
func (t *IntegrationRefreshTask) doMerkleUpdates(txn txn.Txn, storeInteg, serverIntegration *models.Integration) (err error) {
	storeMerkle := imerkle.New(storeInteg)
	serverMerkle := imerkle.New(serverIntegration)

	// Make updates to capabilities as needed
	if !bytes.Equal(storeMerkle.RootHash.Sum(nil), serverMerkle.RootHash.Sum(nil)) {
		// Tools
		if !bytes.Equal(storeMerkle.ToolsHash.Sum(nil), serverMerkle.ToolsHash.Sum(nil)) {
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
		if !bytes.Equal(storeMerkle.ResourcesHash.Sum(nil), serverMerkle.ResourcesHash.Sum(nil)) {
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
		if !bytes.Equal(storeMerkle.PromptsHash.Sum(nil), serverMerkle.PromptsHash.Sum(nil)) {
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

	// Always update the integration because the LastRefresh needs to be updated
	// even if nothing else changed
	if err = txn.UpdateIntegration(serverIntegration); err != nil {
		t.logError(err, "could not update an integration in the store", false)
		return err
	}

	return nil
}

// Logs an error, optionally as just a warning.
func (t *IntegrationRefreshTask) logError(err error, msg string, asWarning bool) {
	if asWarning {
		log.Warn().Err(err).Str("integration_id", t.integrationID.String()).Msg("integration refresh task error: " + msg)
		return
	}
	log.Error().Err(err).Str("integration_id", t.integrationID.String()).Msg("integration refresh task error: " + msg)
}
