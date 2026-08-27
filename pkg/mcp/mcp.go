// Package mcp connects Endeavor integrations to remote Model Context Protocol
// servers and exposes their selected tools through the protocol-neutral tools
// provider.
//
// # Public API
//
// Use [NewClient] and [Client.DiscoverCatalog] when working with one integration.
// Use [NewResolver] when a task needs tools selected by an experiment, release,
// or explicit capability IDs. The resolver returns a generic capability
// provider that currently exposes the tool provider directly.
//
// Tools are listed and invoked through the provider:
//
//	provider, err := resolver.ResolveProvider(ctx, scope)
//	if err != nil {
//	    return err
//	}
//	definitions, err := provider.ListTools(ctx)
//	if err != nil {
//	    return err
//	}
//
//	result, err := provider.InvokeTool(ctx, capabilities.ToolCall{
//	    CallID:        modelCallID,
//	    IntegrationID: integrationID,
//	    Name:          modelToolName,
//	    Arguments:     argumentsJSON,
//	})
//	if err != nil {
//	    return err
//	}
//
// The provider returns only selected, active tools. It preserves the model call
// ID, maps duplicate names to distinct model-facing names, and returns remote
// tool errors in capabilities.ToolResult.
//
// # MCP initialization
//
// Compose MCP with its narrow storage port and the OAuth manager (See pkg/oauth
// docs for details on OAuth configuration):
//
//	err := mcp.Initialize(mcpStorage, oauthManager)
//	if err != nil {
//	    return err
//	}
//	mcp.Start()
//	defer mcp.Shutdown()
//
// The refresh service updates integration capabilities and retains stable
// capability records when an experiment or release still references one.
// The mcp/refresh package exposes RefreshControllerTask and
// IntegrationRefreshTask for applications that use the Endeavor task queue.
//
// # Errors
//
// Treat [ErrOAuthRequired] and [ErrRegistrationRequired] as actionable
// integration states. Tool routing errors such as [ErrToolNotSelected] and
// [ErrIntegrationNotFound] indicate that a call was not sent to the remote
// server.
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
	resolver    *CapabilityResolver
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
	composition.resolver = NewResolver(storage, manager)
	composition.refresh = refresh.New(storage, composition.discoverCatalog, integrationStatus)

	if err := daikon.Register(refresh.NewIntegrationWorker(runRefresh)); err != nil {
		return err
	}
	if err := daikon.Register(refresh.NewControllerWorker(listIntegrations, refresh.ControllerConfig{
		RefreshControllerInterval:  cfg.MCP.RefreshControllerInterval,
		IntegrationRefreshInterval: cfg.MCP.IntegrationRefreshInterval,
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

// GetCapabilitiesFactory returns the request-scoped capability resolver
// installed during MCP initialization.
func GetCapabilitiesFactory() (CapabilitiesFactory, bool) {
	gatewayMu.RLock()
	defer gatewayMu.RUnlock()
	if gateway == nil || gateway.resolver == nil {
		return nil, false
	}
	return gateway.resolver, true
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
