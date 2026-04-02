package mcp

import (
	"bytes"
	"context"
	"log/slog"
	"slices"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
)

// ############################################################################
// Refresh Controller Task
// ############################################################################

// Checks all active [models.Integration] to determine if their server data or
// capabilities (such as [models.MCPTool]) require refreshing. If so, it will
// queue an [IntegrationRefreshTask].
type RefreshControllerTask struct {
	store  store.Store
	queue  *radish.TaskManager
	config config.MCPConfig
}

// Ensure RefreshControllerTask implements the [radish.Task] interface.
var _ radish.Task = (*RefreshControllerTask)(nil)

// Checks for [models.Integration] that need refreshing and queues an
// [IntegrationRefreshTask] to run if so.
func (t *RefreshControllerTask) Do(ctx context.Context) (err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.refresh.controller")
	defer func() { spanEnd("refresh controller cycle completed", err) }()

	rlog.DebugAttrs(ctx, "started mcp refresh controller task",
		slog.Duration("refresh_controller_interval", t.config.RefreshControllerInterval),
		slog.Duration("integration_refresh_interval", t.config.IntegrationRefreshInterval),
	)

	// If the MCP server was shutdown then exit this task immediately
	if gw == nil {
		return nil
	}

	// List the integrations
	var integrations *models.IntegrationsPage
	if integrations, err = t.store.ListIntegrations(ctx, &models.ULIDCursor{}); err != nil || integrations == nil {
		rlog.ErrorAttrs(ctx, "could not list the integrations from the store", slog.Any("err", err))
		if err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.list_integrations_failed",
				teltrace.EndeavorString("error", err.Error()),
			)
		}
		return err
	}
	span.SetAttributes(teltrace.EndeavorInt("mcp.integrations.scanned", len(integrations.Integrations)))

	// If an active integration needs to be refreshed, queue an integration
	// refresh task
	for _, integration := range integrations.Integrations {
		isDisabled := integration.Status == enum.IntegrationStatusDisabled
		isRefreshable := !integration.LastRefresh.Valid || time.Now().After(integration.LastRefresh.Time.Add(t.config.IntegrationRefreshInterval))

		if !isDisabled && isRefreshable {
			if err = t.queue.Queue(
				&IntegrationRefreshTask{
					Store:         gw.store,
					IntegrationID: integration.ID,
				},
				radish.WithContext(teltrace.DetachContextForAsync(ctx)),
				radish.WithRetries(3),
				radish.WithBackOff(backoff.NewExponentialBackOff()),
			); err != nil {
				rlog.ErrorAttrs(ctx, "could not queue integration refresh task",
					slog.Any("err", err),
					slog.String("integration_id", integration.ID.String()),
				)
				qev := slices.Concat(
					teltrace.UlidAttrs("integration.id", integration.ID),
					[]attribute.KeyValue{teltrace.EndeavorString("error", err.Error())},
				)
				teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.queue_refresh_failed", qev...)
				return err
			}
		}
	}

	// Schedule this task to run again
	if err = t.queue.Delay(
		t.config.RefreshControllerInterval,
		&RefreshControllerTask{
			store:  t.store,
			queue:  t.queue,
			config: t.config,
		},
		radish.WithContext(teltrace.DetachContextForAsync(ctx)),
		radish.WithRetries(3),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		rlog.ErrorAttrs(ctx, "could not schedule next refresh controller task run", slog.Any("err", err))
		teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.schedule_next_failed",
			teltrace.EndeavorString("error", err.Error()),
		)
		return err
	}

	rlog.DebugAttrs(ctx, "completed mcp refresh controller task")
	return nil
}

// ############################################################################
// Integration Refresh Task
// ############################################################################

// Refreshes an [models.Integration] and related MCP capabilities (such as
// [models.MCPTool])
type IntegrationRefreshTask struct {
	Store         store.Store
	IntegrationID ulid.ULID
}

// Ensure IntegrationRefreshTask implements the [radish.Task] interface.
var _ radish.Task = (*IntegrationRefreshTask)(nil)

// Refreshes the integration and it's capabilities in the store if necessary.
func (t *IntegrationRefreshTask) Do(ctx context.Context) (err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.refresh",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", t.IntegrationID.String())))
	defer func() { spanEnd("integration refresh committed", err) }()

	var (
		txn    txn.Txn
		client Client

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

	rlog.DebugAttrs(ctx, "started mcp integration refresh task", slog.String("integration_id", t.IntegrationID.String()))

	// Get an MCP client
	// NOTE: this ensures that the integration is marked as "connected" before
	// we start our transaction below
	if client, err = gw.cache.GetOrCreate(t.IntegrationID, NewClient); err != nil {
		t.logError(ctx, err, "could not get or create client session", false)
		return err
	}
	session := client.ClientSession

	// Start a transaction
	if txn, err = t.Store.Begin(ctx, store.WriteOpts); err != nil {
		t.logError(ctx, err, "could not begin transaction", false)
		return err
	}
	defer txn.Rollback()

	// Retrieve the integration from the store
	if integration, err = txn.RetrieveIntegration(t.IntegrationID); err != nil {
		t.logError(ctx, err, "could not retrieve the integration from the store", false)
		return err
	}

	// Retrieve the integration's capabilities from the store
	if tools, err = txn.ListMCPTools(t.IntegrationID, nil); err != nil {
		t.logError(ctx, err, "could not list mcp tools from the store", false)
		return err
	}
	integration.SetTools(tools.Tools)

	if resources, err = txn.ListMCPResources(t.IntegrationID, nil); err != nil {
		t.logError(ctx, err, "could not list mcp resources from the store", false)
		return err
	}
	integration.SetResources(resources.Resources)

	if prompts, err = txn.ListMCPPrompts(t.IntegrationID, nil); err != nil {
		t.logError(ctx, err, "could not list mcp prompts from the store", false)
		return err
	}
	integration.SetPrompts(prompts.Prompts)

	// Session health check
	if err = session.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
		// Close/delete the old client
		_ = client.Close()
		gw.cache.Delete(t.IntegrationID)

		// Create a brand new client
		if client, err = gw.cache.GetOrCreate(t.IntegrationID, NewClient); err != nil {
			t.logError(ctx, err, "could not get or create client session", false)
			return err
		}
		session = client.ClientSession

		// Session health check two
		if err = session.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
			t.logError(ctx, err, "could not ping mcp server after creating a new session", false)

			// Close/delete the client again
			_ = client.Close()
			gw.cache.Delete(t.IntegrationID)

			// Update the integration status to 'error'
			integration.Status = enum.IntegrationStatusError
			if uerr := txn.UpdateIntegration(integration); uerr != nil {
				t.logError(ctx, uerr, "error updating integration status", false)
			}

			return err
		}
	}

	// Create a the server integration copy
	if serverIntegration, err = integration.CopyFromInit(session.InitializeResult()); err != nil {
		t.logError(ctx, err, "could not copy mcp integration with new server data", false)
		return err
	}

	// Get the server's capabilities
	if serverTools, err = ListTools(ctx, serverIntegration); err != nil {
		if !errors.Is(err, errors.ErrServerNotCapable) {
			t.logError(ctx, err, "could not list mcp server tools", false)
			return err
		}
	}
	serverIntegration.SetTools(serverTools)

	if serverResources, err = ListResources(ctx, serverIntegration); err != nil {
		if !errors.Is(err, errors.ErrServerNotCapable) {
			t.logError(ctx, err, "could not list mcp server resources", false)
			return err
		}
	}
	serverIntegration.SetResources(serverResources)

	if serverPrompts, err = ListPrompts(ctx, serverIntegration); err != nil {
		if !errors.Is(err, errors.ErrServerNotCapable) {
			t.logError(ctx, err, "could not list mcp server prompts", false)
			return err
		}
	}
	serverIntegration.SetPrompts(serverPrompts)

	// Perform required updates using integration comparisons
	var changed bool
	if changed, err = t.doIntegrationUpdates(ctx, txn, integration, serverIntegration); err != nil {
		t.logError(ctx, err, "could not perform required comparisons and updates", false)
		return err
	}
	span.SetAttributes(teltrace.EndeavorBool("mcp.integration.changed", changed))

	// Commit the transaction
	if err = txn.Commit(); err != nil {
		t.logError(ctx, err, "could not commit the transaction", false)
		return err
	}

	// Update the client's integration and update the client in the cache
	client.Integration = *serverIntegration
	gw.cache.Put(t.IntegrationID, client)

	rlog.DebugAttrs(ctx, "completed mcp integration refresh task", slog.String("integration_id", t.IntegrationID.String()))
	return nil
}

// ############################################################################
// Integration Refresh Task Helpers
// ############################################################################

// Compares the two integrations and performs required updates using the
// transaction. Returns true if the integration was changed, false otherwise.
func (t *IntegrationRefreshTask) doIntegrationUpdates(ctx context.Context, txn txn.Txn, storeInteg, serverIntegration *models.Integration) (changed bool, err error) {
	storeCmp := compare.New(storeInteg)
	serverCmp := compare.New(serverIntegration)

	// Make updates to capabilities as needed
	if !bytes.Equal(storeCmp.RootHash.Sum(nil), serverCmp.RootHash.Sum(nil)) {
		// Tools
		if !bytes.Equal(storeCmp.ToolsHash.Sum(nil), serverCmp.ToolsHash.Sum(nil)) {
			for _, tool := range compare.CreateTools(storeCmp, serverCmp) {
				if err = txn.CreateMCPTool(tool); err != nil {
					t.logError(ctx, err, "could not create a tool in the store", false)
					return false, err
				}
			}

			for _, tool := range compare.UpdateTools(storeCmp, serverCmp) {
				if err = txn.UpdateMCPTool(tool); err != nil {
					t.logError(ctx, err, "could not update a tool in the store", false)
					return false, err
				}
			}

			for _, tool := range compare.DeleteTools(storeCmp, serverCmp) {
				if err = txn.DeleteMCPTool(tool.ID); err != nil {
					t.logError(ctx, err, "could not delete a tool in the store", false)
					return false, err
				}
			}
		}

		// Resources
		if !bytes.Equal(storeCmp.ResourcesHash.Sum(nil), serverCmp.ResourcesHash.Sum(nil)) {
			for _, resource := range compare.CreateResources(storeCmp, serverCmp) {
				if err = txn.CreateMCPResource(resource); err != nil {
					t.logError(ctx, err, "could not create a resource in the store", false)
					return false, err
				}
			}

			for _, resource := range compare.UpdateResources(storeCmp, serverCmp) {
				if err = txn.UpdateMCPResource(resource); err != nil {
					t.logError(ctx, err, "could not update a resource in the store", false)
					return false, err
				}
			}

			for _, resource := range compare.DeleteResources(storeCmp, serverCmp) {
				if err = txn.DeleteMCPResource(resource.ID); err != nil {
					t.logError(ctx, err, "could not delete a resource in the store", false)
					return false, err
				}
			}
		}

		// Prompts
		if !bytes.Equal(storeCmp.PromptsHash.Sum(nil), serverCmp.PromptsHash.Sum(nil)) {
			for _, prompt := range compare.CreatePrompts(storeCmp, serverCmp) {
				if err = txn.CreateMCPPrompt(prompt); err != nil {
					t.logError(ctx, err, "could not create a prompt in the store", false)
					return false, err
				}
			}

			for _, prompt := range compare.UpdatePrompts(storeCmp, serverCmp) {
				if err = txn.UpdateMCPPrompt(prompt); err != nil {
					t.logError(ctx, err, "could not update a prompt in the store", false)
					return false, err
				}
			}

			for _, prompt := range compare.DeletePrompts(storeCmp, serverCmp) {
				if err = txn.DeleteMCPPrompt(prompt.ID); err != nil {
					t.logError(ctx, err, "could not delete a prompt in the store", false)
					return false, err
				}
			}
		}
	}

	// Always update the integration because the LastRefresh needs to be updated
	// even if nothing else changed
	if err = txn.UpdateIntegration(serverIntegration); err != nil {
		t.logError(ctx, err, "could not update an integration in the store", false)
		return false, err
	}

	changed = !bytes.Equal(storeCmp.RootHash.Sum(nil), serverCmp.RootHash.Sum(nil))
	return changed, nil
}

// Logs an error, optionally as just a warning.
func (t *IntegrationRefreshTask) logError(ctx context.Context, err error, msg string, asWarning bool) {
	full := "integration refresh task error: " + msg
	if asWarning {
		rlog.WarnAttrs(ctx, full, slog.Any("err", err), slog.String("integration_id", t.IntegrationID.String()))
		return
	}
	rlog.ErrorAttrs(ctx, full, slog.Any("err", err), slog.String("integration_id", t.IntegrationID.String()))
}
