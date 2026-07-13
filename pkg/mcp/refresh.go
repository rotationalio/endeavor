package mcp

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/trace"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/mcp/session"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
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
	store   *store.Store
	queue   *radish.TaskManager
	config  config.MCPConfig
	startup bool // true only for the first controller run queued from [Start]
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
	if _, ok := SnapshotGateway(); !ok {
		rlog.DebugAttrs(ctx, "mcp refresh: skip; gateway not initialized")
		teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.skip_no_gateway")
		return nil
	}

	// List integrations.
	var integrations []*models.Integration
	if integrations, err = t.store.ListIntegrations(ctx, &filter.Filter{}); err != nil {
		rlog.ErrorAttrs(ctx, "could not list the integrations from the store", slog.Any("err", err))
		teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.list_integrations_failed")
		return err
	}
	span.SetAttributes(attrs.Int("mcp.integrations.scanned", len(integrations)))

	// If an active integration needs to be refreshed, queue an integration
	// refresh task
	for _, integration := range integrations {
		if !shouldQueueIntegrationRefresh(integration, t.config.IntegrationRefreshInterval, t.startup) {
			continue
		}
		if err = t.queue.Queue(
			&IntegrationRefreshTask{
				Store:         t.store,
				IntegrationID: integration.ID,
			},
			radish.WithContext(teltrace.DetachContextForAsync(ctx)),
			radish.WithRetries(1),
			radish.WithBackOff(backoff.NewExponentialBackOff()),
		); err != nil {
			rlog.ErrorAttrs(ctx, "could not queue integration refresh task",
				slog.Any("err", err),
				slog.String("integration_id", integration.ID.String()),
			)
			teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.queue_refresh_failed", attrs.ULID(resource.Integration, integration.ID))
			return err
		}
	}

	// Schedule this task to run again
	if err = t.queue.Delay(
		t.config.RefreshControllerInterval,
		&RefreshControllerTask{
			store:   t.store,
			queue:   t.queue,
			config:  t.config,
			startup: false,
		},
		radish.WithContext(teltrace.DetachContextForAsync(ctx)),
		radish.WithRetries(3),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		rlog.ErrorAttrs(ctx, "could not schedule next refresh controller task run", slog.Any("err", err))
		teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.schedule_next_failed")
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
	Store         *store.Store
	IntegrationID ulid.ULID
}

// Ensure IntegrationRefreshTask implements the [radish.Task] interface.
var _ radish.Task = (*IntegrationRefreshTask)(nil)

// Refreshes the integration and it's capabilities in the store if necessary.
func (t *IntegrationRefreshTask) Do(ctx context.Context) (err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.refresh",
		trace.WithAttributes(attrs.ULID(resource.Integration, t.IntegrationID)))
	defer func() { spanEnd("integration refresh committed", err) }()

	var (
		client   *Client
		readTxn  *store.Txn
		writeTxn *store.Txn

		// Store integration and capabilities

		integration                 *models.Integration
		tools                       []*models.MCPTool
		inputSchemas, outputSchemas []*compare.ToolSchemaData
		resources                   []*models.MCPResource
		prompts                     []*models.MCPPrompt

		// MCP Server integration and capabilities

		serverIntegration                       *models.Integration
		serverTools                             []*models.MCPTool
		serverInputSchemas, serverOutputSchemas []*compare.ToolSchemaData
		serverResources                         []*models.MCPResource
		serverPrompts                           []*models.MCPPrompt
	)

	gw, ok := SnapshotGateway()
	if !ok {
		rlog.DebugAttrs(ctx, "mcp refresh: skip; gateway not initialized", slog.String("integration_id", t.IntegrationID.String()))
		teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.skip_no_gateway")
		return nil
	}

	rlog.DebugAttrs(ctx, "started mcp integration refresh task", slog.String("integration_id", t.IntegrationID.String()))

	// If an OAuth connect job is in progress, skip the refresh. Another refresh
	// will be started after the OAuth connect job completes.
	if oauthConnectInProgress(gw, t.IntegrationID) {
		rlog.DebugAttrs(ctx, "mcp refresh: skip; oauth connect job in progress",
			slog.String("integration_id", t.IntegrationID.String()))
		teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.skip_oauth_connect_busy")
		return nil
	}

	// Get an MCP client
	// NOTE: this ensures that the integration is marked as "connected" before
	// we open the read and write store transactions below.
	teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.cache_get_or_create_attempt",
		attrs.ULID(resource.Integration, t.IntegrationID))
	if client, err = getOrCreateIntegrationClient(ctx, t.IntegrationID); err != nil {
		return t.persistRefreshErr(ctx, err, "could not get or create client session")
	}

	// Session health: ping under read lock; reconnect + verify ping on failure.
	if err = client.EnsureSessionHealthy(ctx); err != nil {
		return t.persistRefreshErr(ctx, err, "mcp refresh: ensure session healthy failed")
	}

	// Update the client in the cache
	gw.cache.Put(t.IntegrationID, client)

	// Read transaction: load integration and persisted capabilities only (no MCP I/O while
	// holding a DB transaction). Store snapshot may differ from DB by the time the write
	// transaction runs; refresh still applies server state.
	if readTxn, err = t.Store.BeginReadOnly(ctx); err != nil {
		t.logError(ctx, err, "could not begin read transaction", false)
		return err
	}
	defer readTxn.Rollback()

	// Retrieve the integration from the store
	if integration, err = readTxn.RetrieveIntegration(t.IntegrationID); err != nil {
		_ = readTxn.Rollback()
		t.logError(ctx, err, "could not retrieve the integration from the store", false)
		return err
	}

	// Retrieve the integration's capabilities from the store
	toolsFilter := (&filter.Filter{}).Where("integration_id", filter.Eq, t.IntegrationID)
	var toolsCursor tidal.Cursor[*models.MCPTool]
	if toolsCursor, err = readTxn.ListMCPTools(toolsFilter); err != nil {
		_ = readTxn.Rollback()
		t.logError(ctx, err, "could not list mcp tools from the store", false)
		return err
	}
	defer toolsCursor.CloseRows()
	if tools, err = toolsCursor.List(); err != nil {
		t.logError(ctx, err, "could not read mcp tools cursor", false)
		return err
	}
	if inputSchemas, outputSchemas, err = t.loadStoreToolSchemas(readTxn, tools); err != nil {
		t.logError(ctx, err, "could not load stored mcp tool schemas", false)
		return err
	}

	resourcesFilter := (&filter.Filter{}).Where("integration_id", filter.Eq, t.IntegrationID)
	var resourcesCursor tidal.Cursor[*models.MCPResource]
	if resourcesCursor, err = readTxn.ListMCPResources(resourcesFilter); err != nil {
		_ = readTxn.Rollback()
		t.logError(ctx, err, "could not list mcp resources from the store", false)
		return err
	}
	defer resourcesCursor.CloseRows()
	if resources, err = resourcesCursor.List(); err != nil {
		t.logError(ctx, err, "could not read mcp resources cursor", false)
		return err
	}

	promptsFilter := (&filter.Filter{}).Where("integration_id", filter.Eq, t.IntegrationID)
	var promptsCursor tidal.Cursor[*models.MCPPrompt]
	if promptsCursor, err = readTxn.ListMCPPrompts(promptsFilter); err != nil {
		_ = readTxn.Rollback()
		t.logError(ctx, err, "could not list mcp prompts from the store", false)
		return err
	}
	defer promptsCursor.CloseRows()
	if prompts, err = promptsCursor.List(); err != nil {
		t.logError(ctx, err, "could not read mcp prompts cursor", false)
		return err
	}

	// Commit the read transaction
	if err = readTxn.Commit(); err != nil {
		t.logError(ctx, err, "could not commit read transaction", false)
		return err
	}

	// Snapshot initialize result for serverIntegration copy (stable view under read lock).
	initRes, err := session.RunWithSessionRLock(&client.session, func(s *mcpsdk.ClientSession) (*mcpsdk.InitializeResult, error) {
		return s.InitializeResult(), nil
	})
	if err != nil {
		if errors.Is(err, session.ErrNoLiveSession) {
			t.logError(ctx, err, "mcp refresh: no session after health check", false)
			return ErrNoClientSession
		}
		t.logError(ctx, err, "mcp refresh: read initialize result failed", false)
		return err
	}

	if initRes == nil {
		t.logError(ctx, ErrNoClientSession, "mcp refresh: no session after health check", false)
		return ErrNoClientSession
	}

	// Create a the server integration copy
	if serverIntegration, err = integration.CopyFromInit(initRes); err != nil {
		t.logError(ctx, err, "could not copy mcp integration with new server data", false)
		return err
	}

	// Get the server's capabilities
	if serverTools, serverInputSchemas, serverOutputSchemas, err = ListTools(ctx, serverIntegration); err != nil {
		if !errors.Is(err, ErrServerNotCapable) {
			t.logError(ctx, err, "could not list mcp server tools", false)
			return err
		}
	}

	if serverResources, err = ListResources(ctx, serverIntegration); err != nil {
		if !errors.Is(err, ErrServerNotCapable) {
			t.logError(ctx, err, "could not list mcp server resources", false)
			return err
		}
	}

	if serverPrompts, err = ListPrompts(ctx, serverIntegration); err != nil {
		if !errors.Is(err, ErrServerNotCapable) {
			t.logError(ctx, err, "could not list mcp server prompts", false)
			return err
		}
	}

	// Start a write transaction
	if writeTxn, err = t.Store.Begin(ctx, nil); err != nil {
		t.logError(ctx, err, "could not begin write transaction", false)
		return err
	}
	defer writeTxn.Rollback()

	// Perform required updates using integration comparisons
	var changed bool
	if changed, err = t.doIntegrationUpdates(
		ctx, writeTxn,
		integration, tools, inputSchemas, outputSchemas, resources, prompts,
		serverIntegration, serverTools, serverInputSchemas, serverOutputSchemas, serverResources, serverPrompts,
	); err != nil {
		t.logError(ctx, err, "could not perform required comparisons and updates", false)
		return err
	}
	span.SetAttributes(attrs.Bool("mcp.integration.changed", changed))

	// Commit the write transaction
	if err = writeTxn.Commit(); err != nil {
		t.logError(ctx, err, "could not commit write transaction", false)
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

// persistRefreshErr calls persistErrStatus and logs the status update result.
func (t *IntegrationRefreshTask) persistRefreshErr(ctx context.Context, cause error, clientErrLogMsg string) error {
	written, matched, perr := persistErrStatus(ctx, t.IntegrationID, cause, false)
	if perr != nil {
		t.logError(ctx, perr, "mcp refresh: could not persist integration status", false)
		return perr
	}
	if !matched {
		t.logError(ctx, cause, clientErrLogMsg, false)
		return cause
	}
	if written != 0 {
		if written == client.StatusRegRequired {
			t.logError(ctx, cause, "integration marked reg_required (client registration not available)", true)
		} else {
			t.logError(ctx, cause, "integration marked auth_required pending browser oauth", true)
		}
	}
	return nil
}

// Creates and updates MCP tool schemas in the store based on the comparison.
func (t *IntegrationRefreshTask) syncMCPToolSchemas(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	for _, schema := range compare.CreateInputSchemas(storeCmp, serverCmp) {
		if _, err := txn.CreateSchema(schema.Schema); err != nil {
			t.logError(ctx, err, "could not create an input tool schema in the store", false)
			return err
		}
	}
	for _, schema := range compare.UpdateInputSchemas(storeCmp, serverCmp) {
		if err := txn.UpdateSchema(schema.Schema); err != nil {
			t.logError(ctx, err, "could not update an input tool schema in the store", false)
			return err
		}
	}
	for _, schema := range compare.CreateOutputSchemas(storeCmp, serverCmp) {
		if _, err := txn.CreateSchema(schema.Schema); err != nil {
			t.logError(ctx, err, "could not create an output tool schema in the store", false)
			return err
		}
	}
	for _, schema := range compare.UpdateOutputSchemas(storeCmp, serverCmp) {
		if err := txn.UpdateSchema(schema.Schema); err != nil {
			t.logError(ctx, err, "could not update an output tool schema in the store", false)
			return err
		}
	}

	t.linkToolSchemas(storeCmp, serverCmp)
	return nil
}

// Creates, updates, and deletes MCP tools in the store based on the comparison.
func (t *IntegrationRefreshTask) syncMCPTools(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	for _, tool := range compare.CreateTools(storeCmp, serverCmp) {
		if _, err := txn.CreateMCPTool(tool); err != nil {
			t.logError(ctx, err, "could not create a tool in the store", false)
			return err
		}
	}
	for _, tool := range compare.UpdateTools(storeCmp, serverCmp) {
		if err := txn.UpdateMCPTool(tool); err != nil {
			t.logError(ctx, err, "could not update a tool in the store", false)
			return err
		}
	}
	for _, tool := range compare.DeleteTools(storeCmp, serverCmp) {
		if _, err := txn.DeleteMCPTool(tool.ID); err != nil {
			t.logError(ctx, err, "could not delete a tool in the store", false)
			return err
		}
	}
	return nil
}

// Deletes MCP tool schemas after their tool references have been removed.
func (t *IntegrationRefreshTask) deleteMCPToolSchemas(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	for _, schema := range compare.DeleteInputSchemas(storeCmp, serverCmp) {
		if _, err := txn.DeleteSchema(schema.Schema.ID); err != nil {
			t.logError(ctx, err, "could not delete an input tool schema from the store", false)
			return err
		}
	}
	for _, schema := range compare.DeleteOutputSchemas(storeCmp, serverCmp) {
		if _, err := txn.DeleteSchema(schema.Schema.ID); err != nil {
			t.logError(ctx, err, "could not delete an output tool schema from the store", false)
			return err
		}
	}
	return nil
}

// Creates, updates, and deletes MCP resources in the store based on the comparison.
func (t *IntegrationRefreshTask) syncMCPResources(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	if bytes.Equal(storeCmp.ResourcesHash.Sum(nil), serverCmp.ResourcesHash.Sum(nil)) {
		return nil
	}
	for _, resource := range compare.CreateResources(storeCmp, serverCmp) {
		if _, err := txn.CreateMCPResource(resource); err != nil {
			t.logError(ctx, err, "could not create a resource in the store", false)
			return err
		}
	}
	for _, resource := range compare.UpdateResources(storeCmp, serverCmp) {
		if err := txn.UpdateMCPResource(resource); err != nil {
			t.logError(ctx, err, "could not update a resource in the store", false)
			return err
		}
	}
	for _, resource := range compare.DeleteResources(storeCmp, serverCmp) {
		if _, err := txn.DeleteMCPResource(resource.ID); err != nil {
			t.logError(ctx, err, "could not delete a resource in the store", false)
			return err
		}
	}
	return nil
}

// Creates, updates, and deletes MCP prompts in the store based on the comparison.
func (t *IntegrationRefreshTask) syncMCPPrompts(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	if bytes.Equal(storeCmp.PromptsHash.Sum(nil), serverCmp.PromptsHash.Sum(nil)) {
		return nil
	}
	for _, prompt := range compare.CreatePrompts(storeCmp, serverCmp) {
		if _, err := txn.CreateMCPPrompt(prompt); err != nil {
			t.logError(ctx, err, "could not create a prompt in the store", false)
			return err
		}
	}
	for _, prompt := range compare.UpdatePrompts(storeCmp, serverCmp) {
		if err := txn.UpdateMCPPrompt(prompt); err != nil {
			t.logError(ctx, err, "could not update a prompt in the store", false)
			return err
		}
	}
	for _, prompt := range compare.DeletePrompts(storeCmp, serverCmp) {
		if _, err := txn.DeleteMCPPrompt(prompt.ID); err != nil {
			t.logError(ctx, err, "could not delete a prompt in the store", false)
			return err
		}
	}
	return nil
}

// Loads the input and output tool schemas from the store for a list of MCP tools.
func (t *IntegrationRefreshTask) loadStoreToolSchemas(txn *store.Txn, tools []*models.MCPTool) (input, output []*compare.ToolSchemaData, err error) {
	for _, tool := range tools {
		if tool.InputSchema.Valid {
			var schema *models.Schema
			if schema, err = txn.RetrieveSchema(tool.InputSchema.ULID); err != nil {
				return nil, nil, err
			}
			schema.NormalizeJSON()
			input = append(input, &compare.ToolSchemaData{ToolName: tool.Name, Schema: schema})
		}

		if tool.OutputSchema.Valid {
			var schema *models.Schema
			if schema, err = txn.RetrieveSchema(tool.OutputSchema.ULID); err != nil {
				return nil, nil, err
			}
			schema.NormalizeJSON()
			output = append(output, &compare.ToolSchemaData{ToolName: tool.Name, Schema: schema})
		}
	}
	return input, output, nil
}

// Links the input and output tool schemas to the MCP tools in the comparison.
func (t *IntegrationRefreshTask) linkToolSchemas(storeCmp, serverCmp *compare.IntegrationCompare) {
	for name, schema := range serverCmp.InputSchemasNode {
		if stored, ok := storeCmp.InputSchemasNode[name]; ok {
			schema.Schema.BaseModel = stored.Schema.BaseModel
		}
	}
	for name, schema := range serverCmp.OutputSchemasNode {
		if stored, ok := storeCmp.OutputSchemasNode[name]; ok {
			schema.Schema.BaseModel = stored.Schema.BaseModel
		}
	}

	for name, tool := range serverCmp.ToolsNode {
		tool.InputSchema = ulid.NullULID{}
		if schema, ok := serverCmp.InputSchemasNode[name]; ok && !schema.Schema.ID.IsZero() {
			tool.InputSchema = ulid.NullULID{ULID: schema.Schema.ID, Valid: true}
		}

		tool.OutputSchema = ulid.NullULID{}
		if schema, ok := serverCmp.OutputSchemasNode[name]; ok && !schema.Schema.ID.IsZero() {
			tool.OutputSchema = ulid.NullULID{ULID: schema.Schema.ID, Valid: true}
		}
	}
}

// Compares the two integrations and performs required updates using the
// transaction. Returns true if the integration was changed, false otherwise.
func (t *IntegrationRefreshTask) doIntegrationUpdates(
	ctx context.Context, txn *store.Txn,
	storeInteg *models.Integration, storeTools []*models.MCPTool, storeInputSchemas, storeOutputSchemas []*compare.ToolSchemaData, storeResources []*models.MCPResource, storePrompts []*models.MCPPrompt,
	serverIntegration *models.Integration, serverTools []*models.MCPTool, serverInputSchemas, serverOutputSchemas []*compare.ToolSchemaData, serverResources []*models.MCPResource, serverPrompts []*models.MCPPrompt,
) (changed bool, err error) {
	storeCmp := compare.New(storeInteg, storeTools, storeResources, storePrompts, storeInputSchemas, storeOutputSchemas)
	serverCmp := compare.New(serverIntegration, serverTools, serverResources, serverPrompts, serverInputSchemas, serverOutputSchemas)

	capabilitiesChanged := !bytes.Equal(storeCmp.RootHash.Sum(nil), serverCmp.RootHash.Sum(nil))
	// Make updates to capabilities as needed
	if capabilitiesChanged {
		// Tool schemas must be persisted before tools so their IDs can be
		// attached to the tool rows.
		if err = t.syncMCPToolSchemas(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Tools
		if err = t.syncMCPTools(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Schema deletes happen after tool rows release their references.
		if err = t.deleteMCPToolSchemas(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Resources
		if err = t.syncMCPResources(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Prompts
		if err = t.syncMCPPrompts(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
	}

	// Always update the integration because the LastRefresh needs to be updated
	// even if nothing else changed
	if err = txn.UpdateIntegration(serverIntegration); err != nil {
		t.logError(ctx, err, "could not update an integration in the store", false)
		return false, err
	}

	return capabilitiesChanged, nil
}

// Logs an error, optionally as just a warning.
func (t *IntegrationRefreshTask) logError(ctx context.Context, err error, msg string, asWarning bool) {
	teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.error",
		attrs.ULID(resource.Integration, t.IntegrationID),
		attrs.String("mcp.refresh.message", msg),
		attrs.Bool("warning", asWarning),
	)

	full := "integration refresh task error: " + msg
	if asWarning {
		rlog.WarnAttrs(ctx, full, slog.Any("err", err), slog.String("integration_id", t.IntegrationID.String()))
		return
	}
	rlog.ErrorAttrs(ctx, full, slog.Any("err", err), slog.String("integration_id", t.IntegrationID.String()))
}

// skipRefreshStatuses lists integration statuses for which the refresh
// controller must not queue periodic refresh work.
var skipRefreshStatuses = map[client.Status]struct{}{
	client.StatusAuthRequired: {},
	client.StatusRegRequired:  {},
	client.StatusError:        {},
}

// alwaysQueueRefreshStatuses lists integration statuses for which the refresh
// controller must queue periodic refresh work regardless of the last refresh
// time.
var alwaysQueueRefreshStatuses = map[client.Status]struct{}{
	client.StatusDisconnected: {},
	client.StatusPending:      {},
	client.StatusUnknown:      {},
}

// shouldQueueIntegrationRefresh reports whether the refresh controller should queue
// an [IntegrationRefreshTask] for the integration.
//
// Rules:
// - Disabled integrations are not queued.
// - On startup, every non-disabled integration is queued.
// - OAuth-blocked statuses and error are skipped.
// - Disconnected, pending, and unknown are always queued.
// - Other statuses follow the refresh interval TTL.
func shouldQueueIntegrationRefresh(integ *models.Integration, interval time.Duration, startup bool) bool {
	// Never queue disabled integrations
	if integ.Status == client.StatusDisabled {
		return false
	}

	// On startup, queue every non-disabled integration
	if startup {
		return true
	}

	// Always skip certain statuses
	if _, skip := skipRefreshStatuses[integ.Status]; skip {
		return false
	}

	// Always queue certain statuses
	if _, always := alwaysQueueRefreshStatuses[integ.Status]; always {
		return true
	}

	// Queue if the last refresh was more than the interval ago or if the last
	// refresh was never attempted
	return integ.LastRefresh.IsZero() || time.Now().After(integ.LastRefresh.Time().Add(interval))
}
