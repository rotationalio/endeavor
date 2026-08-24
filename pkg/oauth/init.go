package oauth

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

var ErrNotInitialized = errors.New("oauth: flow manager is not initialized")

// Persistence is the combined durable store used by the OAuth runtime.
//
// NOTE: [oauth.Persistence] embeds both [oauth.Storage] and [oauth.FlowStore],
// so the package passes the same durable adapter to both parts of [FlowManager].
// [NewFlowManager] still accepts the two separate interfaces for isolated
// construction and tests.
type Persistence interface {
	store.Storage
	store.FlowStore
}

var (
	managerMu sync.RWMutex
	manager   *FlowManager
)

// Initialize installs the process-wide OAuth FlowManager.
func Initialize(persistence Persistence) (err error) {
	ctx, _, end := teltrace.StartSpan(context.Background(), tracer, "oauth.initialize")
	defer func() { end("OAuth runtime initialized", err) }()

	if persistence == nil {
		return errors.New("oauth: persistence is required")
	}

	managerMu.Lock()
	manager = NewFlowManager(persistence, persistence)
	managerMu.Unlock()

	rlog.InfoAttrs(ctx, "OAuth runtime initialized")
	return nil
}

// Snapshot returns the configured process-wide FlowManager.
func Snapshot() (*FlowManager, bool) {
	managerMu.RLock()
	defer managerMu.RUnlock()
	return manager, manager != nil
}

// Must returns the configured FlowManager or ErrNotInitialized.
func Must() (*FlowManager, error) {
	if current, ok := Snapshot(); ok {
		return current, nil
	}
	return nil, ErrNotInitialized
}

// Shutdown clears the process-wide OAuth runtime.
func Shutdown() {
	ctx, _, end := teltrace.StartSpan(context.Background(), tracer, "oauth.shutdown")
	defer end("OAuth runtime shut down", nil)

	managerMu.Lock()
	manager = nil
	managerMu.Unlock()
	rlog.InfoAttrs(ctx, "OAuth runtime shut down", slog.String("status", "stopped"))
}
