package mcp

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/trace"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/compare"
	"go.rtnl.ai/endeavor/pkg/mcp/session"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// integrationRefresher performs MCP integration refresh work for one integration.
type integrationRefresher struct {
	Store         *store.Store
	IntegrationID ulid.ULID
}

// run refreshes the integration and its capabilities in the store if necessary.
func (r *integrationRefresher) run(ctx context.Context) (err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.refresh",
		trace.WithAttributes(attrs.ULID(resource.Integration, r.IntegrationID)))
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
		rlog.DebugAttrs(ctx, "mcp refresh: skip; gateway not initialized", slog.String("integration_id", r.IntegrationID.String()))
		teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.skip_no_gateway")
		return nil
	}

	rlog.DebugAttrs(ctx, "started mcp integration refresh task", slog.String("integration_id", r.IntegrationID.String()))

	// If an OAuth connect job is in progress, skip the refresh. Another refresh
	// will be started after the OAuth connect job completes.
	if oauthConnectInProgress(gw, r.IntegrationID) {
		rlog.DebugAttrs(ctx, "mcp refresh: skip; oauth connect job in progress",
			slog.String("integration_id", r.IntegrationID.String()))
		teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.skip_oauth_connect_busy")
		return nil
	}

	// Get an MCP client
	// NOTE: this ensures that the integration is marked as "connected" before
	// we open the read and write store transactions below.
	teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.cache_get_or_create_attempt",
		attrs.ULID(resource.Integration, r.IntegrationID))
	if client, err = getOrCreateIntegrationClient(ctx, r.IntegrationID); err != nil {
		return r.persistRefreshErr(ctx, err, "could not get or create client session")
	}

	// Session health: ping under read lock; reconnect + verify ping on failure.
	if err = client.EnsureSessionHealthy(ctx); err != nil {
		return r.persistRefreshErr(ctx, err, "mcp refresh: ensure session healthy failed")
	}

	// Update the client in the cache
	gw.cache.Put(r.IntegrationID, client)

	// Read transaction: load integration and persisted capabilities only (no MCP I/O while
	// holding a DB transaction). Store snapshot may differ from DB by the time the write
	// transaction runs; refresh still applies server state.
	if readTxn, err = r.Store.BeginReadOnly(ctx); err != nil {
		r.logError(ctx, err, "could not begin read transaction", false)
		return err
	}
	defer readTxn.Rollback()

	// Retrieve the integration from the store
	if integration, err = readTxn.RetrieveIntegration(r.IntegrationID); err != nil {
		_ = readTxn.Rollback()
		r.logError(ctx, err, "could not retrieve the integration from the store", false)
		return err
	}

	// Retrieve the integration's capabilities from the store
	toolsFilter := filter.Where("integration_id", filter.Eq, r.IntegrationID)
	var toolsCursor tidal.Cursor[*models.MCPTool]
	if toolsCursor, err = readTxn.ListMCPTools(toolsFilter); err != nil {
		_ = readTxn.Rollback()
		r.logError(ctx, err, "could not list mcp tools from the store", false)
		return err
	}
	defer toolsCursor.CloseRows()
	if tools, err = toolsCursor.List(); err != nil {
		r.logError(ctx, err, "could not read mcp tools cursor", false)
		return err
	}
	if inputSchemas, outputSchemas, err = r.loadStoreToolSchemas(readTxn, integration, tools); err != nil {
		r.logError(ctx, err, "could not load stored mcp tool schemas", false)
		return err
	}

	resourcesFilter := filter.Where("integration_id", filter.Eq, r.IntegrationID)
	var resourcesCursor tidal.Cursor[*models.MCPResource]
	if resourcesCursor, err = readTxn.ListMCPResources(resourcesFilter); err != nil {
		_ = readTxn.Rollback()
		r.logError(ctx, err, "could not list mcp resources from the store", false)
		return err
	}
	defer resourcesCursor.CloseRows()
	if resources, err = resourcesCursor.List(); err != nil {
		r.logError(ctx, err, "could not read mcp resources cursor", false)
		return err
	}

	promptsFilter := filter.Where("integration_id", filter.Eq, r.IntegrationID)
	var promptsCursor tidal.Cursor[*models.MCPPrompt]
	if promptsCursor, err = readTxn.ListMCPPrompts(promptsFilter); err != nil {
		_ = readTxn.Rollback()
		r.logError(ctx, err, "could not list mcp prompts from the store", false)
		return err
	}
	defer promptsCursor.CloseRows()
	if prompts, err = promptsCursor.List(); err != nil {
		r.logError(ctx, err, "could not read mcp prompts cursor", false)
		return err
	}

	// Commit the read transaction
	if err = readTxn.Commit(); err != nil {
		r.logError(ctx, err, "could not commit read transaction", false)
		return err
	}

	// Snapshot initialize result for serverIntegration copy (stable view under read lock).
	initRes, err := session.RunWithSessionRLock(&client.session, func(s *mcpsdk.ClientSession) (*mcpsdk.InitializeResult, error) {
		return s.InitializeResult(), nil
	})
	if err != nil {
		if errors.Is(err, session.ErrNoLiveSession) {
			r.logError(ctx, err, "mcp refresh: no session after health check", false)
			return ErrNoClientSession
		}
		r.logError(ctx, err, "mcp refresh: read initialize result failed", false)
		return err
	}

	if initRes == nil {
		r.logError(ctx, ErrNoClientSession, "mcp refresh: no session after health check", false)
		return ErrNoClientSession
	}

	// Create a the server integration copy
	if serverIntegration, err = integration.CopyFromInit(initRes); err != nil {
		r.logError(ctx, err, "could not copy mcp integration with new server data", false)
		return err
	}

	// Get the server's capabilities
	if serverTools, serverInputSchemas, serverOutputSchemas, err = ListTools(ctx, serverIntegration); err != nil {
		if !errors.Is(err, ErrServerNotCapable) {
			r.logError(ctx, err, "could not list mcp server tools", false)
			return err
		}
	}

	if serverResources, err = ListResources(ctx, serverIntegration); err != nil {
		if !errors.Is(err, ErrServerNotCapable) {
			r.logError(ctx, err, "could not list mcp server resources", false)
			return err
		}
	}

	if serverPrompts, err = ListPrompts(ctx, serverIntegration); err != nil {
		if !errors.Is(err, ErrServerNotCapable) {
			r.logError(ctx, err, "could not list mcp server prompts", false)
			return err
		}
	}

	// Start a write transaction
	if writeTxn, err = r.Store.Begin(ctx, nil); err != nil {
		r.logError(ctx, err, "could not begin write transaction", false)
		return err
	}
	defer writeTxn.Rollback()

	// Perform required updates using integration comparisons
	var changed bool
	if changed, err = r.doIntegrationUpdates(
		ctx, writeTxn,
		integration, tools, inputSchemas, outputSchemas, resources, prompts,
		serverIntegration, serverTools, serverInputSchemas, serverOutputSchemas, serverResources, serverPrompts,
	); err != nil {
		r.logError(ctx, err, "could not perform required comparisons and updates", false)
		return err
	}
	span.SetAttributes(attrs.Bool("mcp.integration.changed", changed))

	// Commit the write transaction
	if err = writeTxn.Commit(); err != nil {
		r.logError(ctx, err, "could not commit write transaction", false)
		return err
	}

	// Update the client's integration and update the client in the cache
	client.Integration = *serverIntegration
	gw.cache.Put(r.IntegrationID, client)

	rlog.DebugAttrs(ctx, "completed mcp integration refresh task", slog.String("integration_id", r.IntegrationID.String()))
	return nil
}

// ############################################################################
// Integration Refresh Task Helpers
// ############################################################################

// persistRefreshErr calls persistErrStatus and logs the status update result.
func (r *integrationRefresher) persistRefreshErr(ctx context.Context, cause error, clientErrLogMsg string) error {
	written, matched, perr := persistErrStatus(ctx, r.IntegrationID, cause, false)
	if perr != nil {
		r.logError(ctx, perr, "mcp refresh: could not persist integration status", false)
		return perr
	}
	if !matched {
		r.logError(ctx, cause, clientErrLogMsg, false)
		return cause
	}
	if written != 0 {
		if written == types.StatusRegRequired {
			r.logError(ctx, cause, "integration marked reg_required (client registration not available)", true)
		} else {
			r.logError(ctx, cause, "integration marked auth_required pending browser oauth", true)
		}
	}
	return nil
}

// Creates and updates MCP tool schemas in the store based on the comparison.
func (r *integrationRefresher) syncMCPToolSchemas(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	for _, schema := range compare.CreateInputSchemas(storeCmp, serverCmp) {
		if _, err := txn.CreateSchema(schema.Schema); err != nil {
			r.logError(ctx, err, "could not create an input tool schema in the store", false)
			return err
		}
	}
	for _, schema := range compare.UpdateInputSchemas(storeCmp, serverCmp) {
		if err := txn.UpdateSchema(schema.Schema); err != nil {
			r.logError(ctx, err, "could not update an input tool schema in the store", false)
			return err
		}
	}
	for _, schema := range compare.CreateOutputSchemas(storeCmp, serverCmp) {
		if _, err := txn.CreateSchema(schema.Schema); err != nil {
			r.logError(ctx, err, "could not create an output tool schema in the store", false)
			return err
		}
	}
	for _, schema := range compare.UpdateOutputSchemas(storeCmp, serverCmp) {
		if err := txn.UpdateSchema(schema.Schema); err != nil {
			r.logError(ctx, err, "could not update an output tool schema in the store", false)
			return err
		}
	}

	r.linkToolSchemas(storeCmp, serverCmp)
	return nil
}

// Creates, updates, and deletes MCP tools in the store based on the comparison.
func (r *integrationRefresher) syncMCPTools(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	for _, tool := range compare.CreateTools(storeCmp, serverCmp) {
		if _, err := txn.CreateMCPTool(tool); err != nil {
			r.logError(ctx, err, "could not create a tool in the store", false)
			return err
		}
	}
	for _, tool := range compare.UpdateTools(storeCmp, serverCmp) {
		if err := txn.UpdateMCPTool(tool); err != nil {
			r.logError(ctx, err, "could not update a tool in the store", false)
			return err
		}
	}
	for _, tool := range compare.DeleteTools(storeCmp, serverCmp) {
		if _, err := txn.DeleteMCPTool(tool.ID); err != nil {
			r.logError(ctx, err, "could not delete a tool in the store", false)
			return err
		}
	}
	return nil
}

// Deletes MCP tool schemas after their tool references have been removed.
func (r *integrationRefresher) deleteMCPToolSchemas(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	for _, schema := range compare.DeleteInputSchemas(storeCmp, serverCmp) {
		if _, err := txn.DeleteSchema(schema.Schema.ID); err != nil {
			r.logError(ctx, err, "could not delete an input tool schema from the store", false)
			return err
		}
	}
	for _, schema := range compare.DeleteOutputSchemas(storeCmp, serverCmp) {
		if _, err := txn.DeleteSchema(schema.Schema.ID); err != nil {
			r.logError(ctx, err, "could not delete an output tool schema from the store", false)
			return err
		}
	}
	return nil
}

// Creates, updates, and deletes MCP resources in the store based on the comparison.
func (r *integrationRefresher) syncMCPResources(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	if bytes.Equal(storeCmp.ResourcesHash.Sum(nil), serverCmp.ResourcesHash.Sum(nil)) {
		return nil
	}
	for _, resource := range compare.CreateResources(storeCmp, serverCmp) {
		if _, err := txn.CreateMCPResource(resource); err != nil {
			r.logError(ctx, err, "could not create a resource in the store", false)
			return err
		}
	}
	for _, resource := range compare.UpdateResources(storeCmp, serverCmp) {
		if err := txn.UpdateMCPResource(resource); err != nil {
			r.logError(ctx, err, "could not update a resource in the store", false)
			return err
		}
	}
	for _, resource := range compare.DeleteResources(storeCmp, serverCmp) {
		if _, err := txn.DeleteMCPResource(resource.ID); err != nil {
			r.logError(ctx, err, "could not delete a resource in the store", false)
			return err
		}
	}
	return nil
}

// Creates, updates, and deletes MCP prompts in the store based on the comparison.
func (r *integrationRefresher) syncMCPPrompts(ctx context.Context, txn *store.Txn, storeCmp, serverCmp *compare.IntegrationCompare) error {
	if bytes.Equal(storeCmp.PromptsHash.Sum(nil), serverCmp.PromptsHash.Sum(nil)) {
		return nil
	}
	for _, prompt := range compare.CreatePrompts(storeCmp, serverCmp) {
		if _, err := txn.CreateMCPPrompt(prompt); err != nil {
			r.logError(ctx, err, "could not create a prompt in the store", false)
			return err
		}
	}
	for _, prompt := range compare.UpdatePrompts(storeCmp, serverCmp) {
		if err := txn.UpdateMCPPrompt(prompt); err != nil {
			r.logError(ctx, err, "could not update a prompt in the store", false)
			return err
		}
	}
	for _, prompt := range compare.DeletePrompts(storeCmp, serverCmp) {
		if _, err := txn.DeleteMCPPrompt(prompt.ID); err != nil {
			r.logError(ctx, err, "could not delete a prompt in the store", false)
			return err
		}
	}
	return nil
}

// Loads the input and output tool schemas from the store for a list of MCP tools.
func (r *integrationRefresher) loadStoreToolSchemas(txn *store.Txn, integration *models.Integration, tools []*models.MCPTool) (input, output []*compare.ToolSchemaData, err error) {
	if err = txn.LoadMCPToolAssociations(tools, integration); err != nil {
		return nil, nil, err
	}

	for _, tool := range tools {
		if tool.InputSchema != nil {
			schema := tool.InputSchema
			schema.NormalizeJSON()
			input = append(input, &compare.ToolSchemaData{ToolName: tool.Name, Schema: schema})
		}

		if tool.OutputSchema != nil {
			schema := tool.OutputSchema
			schema.NormalizeJSON()
			output = append(output, &compare.ToolSchemaData{ToolName: tool.Name, Schema: schema})
		}
	}
	return input, output, nil
}

// Links the input and output tool schemas to the MCP tools in the comparison.
func (r *integrationRefresher) linkToolSchemas(storeCmp, serverCmp *compare.IntegrationCompare) {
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
		tool.InputSchemaID = ulid.NullULID{}
		if schema, ok := serverCmp.InputSchemasNode[name]; ok && !schema.Schema.ID.IsZero() {
			tool.InputSchemaID = ulid.NullULID{ULID: schema.Schema.ID, Valid: true}
		}

		tool.OutputSchemaID = ulid.NullULID{}
		if schema, ok := serverCmp.OutputSchemasNode[name]; ok && !schema.Schema.ID.IsZero() {
			tool.OutputSchemaID = ulid.NullULID{ULID: schema.Schema.ID, Valid: true}
		}
	}
}

// Compares the two integrations and performs required updates using the
// transaction. Returns true if the integration was changed, false otherwise.
func (r *integrationRefresher) doIntegrationUpdates(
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
		if err = r.syncMCPToolSchemas(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Tools
		if err = r.syncMCPTools(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Schema deletes happen after tool rows release their references.
		if err = r.deleteMCPToolSchemas(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Resources
		if err = r.syncMCPResources(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
		// Prompts
		if err = r.syncMCPPrompts(ctx, txn, storeCmp, serverCmp); err != nil {
			return false, err
		}
	}

	// Always update the integration because the LastRefresh needs to be updated
	// even if nothing else changed
	if err = txn.UpdateIntegration(serverIntegration); err != nil {
		r.logError(ctx, err, "could not update an integration in the store", false)
		return false, err
	}

	return capabilitiesChanged, nil
}

// Logs an error, optionally as just a warning.
func (r *integrationRefresher) logError(ctx context.Context, err error, msg string, asWarning bool) {
	teltrace.AddSpanEvent(ctx, "mcp.integration.refresh.error",
		attrs.ULID(resource.Integration, r.IntegrationID),
		attrs.String("mcp.refresh.message", msg),
		attrs.Bool("warning", asWarning),
	)

	full := "integration refresh task error: " + msg
	if asWarning {
		rlog.WarnAttrs(ctx, full, slog.Any("err", err), slog.String("integration_id", r.IntegrationID.String()))
		return
	}
	rlog.ErrorAttrs(ctx, full, slog.Any("err", err), slog.String("integration_id", r.IntegrationID.String()))
}

// skipRefreshStatuses lists integration statuses for which the refresh
// controller must not queue periodic refresh work.
var skipRefreshStatuses = map[types.Status]struct{}{
	types.StatusAuthRequired: {},
	types.StatusRegRequired:  {},
	types.StatusError:        {},
}

// alwaysQueueRefreshStatuses lists integration statuses for which the refresh
// controller must queue periodic refresh work regardless of the last refresh
// time.
var alwaysQueueRefreshStatuses = map[types.Status]struct{}{
	types.StatusDisconnected: {},
	types.StatusPending:      {},
	types.StatusUnknown:      {},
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
	if integ.Status == types.StatusDisabled {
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
