// Package mcp connects Endeavor to Model Context Protocol servers. It discovers
// their tools, resources, and prompts, supports OAuth setup, and executes the
// tools selected for an experiment or release.
//
// Discovery and execution have different jobs: the catalog describes what a
// server offers; a run's saved selection determines what the model may call.
// Discovering a tool does not authorize its use. Gyro connects these selections
// to Horizon, which owns the model/tool loop and calls the runner's preparation,
// capability, and finalization hooks.
//
// # Initialization and background refresh
//
// Initialize configuration and Daikon before calling [Initialize]. Supply the
// MCP storage adapter and the application's OAuth flow manager. Start the task
// runner before calling [Start], which queues the initial refresh controller:
//
//	if err := mcp.Initialize(mcpStorage, oauthManager); err != nil {
//	    return err
//	}
//	defer mcp.Shutdown()
//	// Start the application's task runner before scheduling refresh work.
//	mcp.Start()
//
// [Gateway] holds the discovery and refresh dependencies. [Shutdown] clears this
// composition; the application remains responsible for stopping its task runner.
// The selected-tool APIs below are composed separately through [NewToolService].
//
// [Client.DiscoverCatalog] reads server metadata and advertised tools, resources,
// and prompts. The pkg/mcp/catalog package builds a reconciliation plan, and
// pkg/mcp/refresh applies it through storage. Refresh preserves capability records
// still referenced by experiments or releases and updates integration status when
// discovery fails. Its RefreshControllerTask schedules IntegrationRefreshTask
// work for individual integrations.
//
// # Loading selected tools
//
// [ToolService] takes two dependencies: [ToolStore] loads saved tool definitions
// and their server IDs, and [ToolClientFactory] supplies a client for each server.
// The production implementations live in pkg/store/mcp/adapter. They load stored
// schemas and integration endpoints and obtain authenticated HTTP clients from
// the OAuth manager where required. The caller supplies trusted tool IDs from
// the experiment's or release's saved selection, not from model output.
//
// Construct the service with [NewToolService], then call [ToolService.LoadTools]
// for each run. It normalizes input schemas, loads each selected ID once, and
// shares one client per server within the returned [ToolSet]. Keep that set local
// to the run: it holds both dispatch bindings and mutable usage counters.
//
// Gyro assigns unique model-facing names and maps them back to the selected
// [ToolID]. [ToolSet.ExecuteTool] checks that ID before dispatching with the
// original remote tool name. Unknown IDs return [ErrToolNotSelected] without a
// remote call. The MCP package does not choose tools for the model or run its own
// inference loop.
//
// # Calls, results, and errors
//
// [Client] wraps the MCP SDK transport. [NewToolClient] adapts it to [ToolClient],
// whose ExecuteTool method accepts the remote name and JSON arguments. Successful
// calls return [ToolResult] with text and optional structured content. Non-text
// content, such as images or audio, is not supported by this execution adapter.
// Catalogued resources and prompts are not executable tools.
//
// [ToolError] separates a safe model-facing Message from a private Cause. When
// Correctable is true, Gyro returns the safe message to Horizon so the model can
// adjust its request. Terminal errors stop execution. Do not copy underlying
// transport errors, OAuth response bodies, or credentials into model-visible
// messages.
//
// Use errors.Is to distinguish [ErrOAuthRequired] and [ErrRegistrationRequired]:
// these require user authorization or client registration, not another inference
// attempt. [ConfigureIntegrationOAuth] supports dynamic registration with nil
// credentials or manual registration with explicit client credentials. Durable
// grants and token refresh belong to pkg/oauth; this package consumes its clients.
// [ErrOAuthUnavailable] means the required OAuth dependency is not configured.
//
// # Usage and finalization
//
// [ToolSet.Usage] returns per-server invocation counts, errors, and latencies.
// Counts include failed remote calls, but not requests rejected before dispatch.
// Reading usage does not persist or reset it. The caller must flush each run's
// deltas once through [UsageRecorder.RecordToolUsage], including when a later
// tool call or inference step fails.
//
// Gyro performs this flush during finalization, independently of generation and
// inference accounting. Keeping these writes separate lets MCP usage survive a
// generation persistence failure without repeating the remote tool call.
package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/mcp/refresh"
	"go.rtnl.ai/endeavor/pkg/oauth"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/mcp")

// OAuthCallbackPath is the server-owned callback path used by durable
// authorization flows.
const OAuthCallbackPath = "/v2/oauth/callback"

// Gateway is the runtime composition held by the MCP package.
type Gateway struct {
	storage     store.Storage
	oauth       OAuthManager
	redirectURL string
	refresh     *refresh.Service
}

var (
	gatewayMu sync.RWMutex
	gateway   *Gateway
)

// Initialize installs the MCP dependency boundary and registers refresh
// workers. Daikon must already be initialized before this method is called.
func Initialize(storage store.Storage, manager *oauth.FlowManager) (err error) {
	ctx, _, end := teltrace.StartSpan(context.Background(), tracer, "mcp.initialize")
	defer func() { end("MCP runtime initialized", err) }()

	if storage == nil {
		return errors.New("mcp: storage is required")
	}
	cfg, err := config.Get()
	if err != nil {
		return fmt.Errorf("mcp: load configuration: %w", err)
	}

	composition := &Gateway{
		storage:     storage,
		oauth:       manager,
		redirectURL: cfg.Origin + OAuthCallbackPath,
	}

	composition.refresh = refresh.New(storage, composition.discoverCatalog, integrationStatus)

	if err := daikon.Register(refresh.NewIntegrationWorker(runRefresh)); err != nil {
		return err
	}
	if err := daikon.Register(refresh.NewControllerWorker(listIntegrations, refresh.ControllerConfig{
		RefreshControllerInterval:  cfg.MCP.Client.RefreshControllerInterval,
		IntegrationRefreshInterval: cfg.MCP.Client.IntegrationRefreshInterval,
	})); err != nil {
		return err
	}

	gatewayMu.Lock()
	gateway = composition
	gatewayMu.Unlock()

	rlog.InfoAttrs(ctx, "MCP runtime initialized",
		slog.Bool("oauth_configured", manager != nil),
	)
	teltrace.AddSpanEvent(ctx, "mcp.runtime.ready",
		attribute.Bool("mcp.oauth_configured", manager != nil),
	)
	return nil
}

// Start queues the initial refresh controller after the task runner starts
func Start() {
	ctx, _, end := teltrace.StartSpan(context.Background(), tracer, "mcp.start")
	defer end("MCP runtime started", nil)

	gw, ok := GetGateway()
	if !ok || gw.storage == nil {
		return
	}

	if _, err := daikon.Enqueue(ctx, &refresh.RefreshControllerTask{}, radish.OnlyOneReplace()); err != nil {
		rlog.WarnAttrs(ctx, "could not enqueue MCP refresh controller",
			slog.String("error_code", "refresh_controller_enqueue_failed"),
			slog.Any("error", err),
		)
		return
	}

	rlog.InfoAttrs(ctx, "MCP runtime started")
}

// runRefresh is the runtime bridge supplied to the refresh worker. Looking up
// the gateway for each task keeps queued work safe across shutdown and restart.
func runRefresh(ctx context.Context, integrationID ulid.ULID) error {
	gw, ok := GetGateway()
	if !ok || gw.refresh == nil {
		return ErrMCPShutdown
	}
	return gw.refresh.Refresh(ctx, integrationID)
}

// listIntegrations is the runtime bridge used by the refresh controller. It
// returns no work when the runtime or its optional listing port is unavailable.
func listIntegrations(ctx context.Context) ([]*models.Integration, error) {
	gw, ok := GetGateway()
	if !ok || gw.storage == nil {
		return nil, ErrMCPShutdown
	}
	return gw.storage.ListIntegrations(ctx)
}

// GetGateway returns the current runtime composition.
func GetGateway() (*Gateway, bool) {
	gatewayMu.RLock()
	defer gatewayMu.RUnlock()
	return gateway, gateway != nil
}

// Configures an integration from its protected endpoint. Nil credentials select
// dynamic registration; non-nil credentials select manual registration.
func ConfigureIntegrationOAuth(ctx context.Context, integrationID ulid.ULID, credentials *oauth.ClientCredentials) error {
	gw, ok := GetGateway()
	if !ok || gw.storage == nil {
		return ErrMCPShutdown
	}
	return gw.configureIntegrationOAuth(ctx, integrationID, credentials)
}

// Shutdown clears the runtime composition.
func Shutdown() {
	ctx, _, end := teltrace.StartSpan(context.Background(), tracer, "mcp.shutdown")
	defer end("MCP runtime shut down", nil)

	gatewayMu.Lock()
	gateway = nil
	gatewayMu.Unlock()
	rlog.InfoAttrs(ctx, "MCP runtime shut down")
}
