package server

// Test-only entry points for the server package. This file is compiled only by `go test`,
// so symbols defined here cannot leak into production builds.

import (
	"net/http"
	"testing"

	"go.rtnl.ai/endeavor/pkg/config"
	horizon "go.rtnl.ai/endeavor/pkg/horizon/handler"
	"go.rtnl.ai/endeavor/pkg/store"
)

//=============================================================================
// NewForTest (post-construction monkey-patch entry point)
//=============================================================================

// TestOption mutates a [Server] after [New] returns. Tests use these to patch fields
// the production constructor sets, without exposing those knobs in [New] itself.
type TestOption func(*Server)

// NewForTest calls [New] and applies opts to monkey-patch the returned [Server].
// Defined in export_test.go so it cannot be called from production code; the
// [testing.TB] argument both gates that and lets the helper fail the test directly.
func NewForTest(tb testing.TB, opts ...TestOption) *Server {
	tb.Helper()
	s, err := New()
	if err != nil {
		tb.Fatalf("server.NewForTest: %v", err)
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

//=============================================================================
// Test accessors moved out of production server.go
//=============================================================================

// Store returns the underlying [store.Store] for tests to wire mock callbacks.
func (s *Server) Store() store.Store {
	return s.store
}

// HTTPHandler returns the root [http.Handler] (the [gin.Engine]) for in-process tests
// such as [httptest.Server]. It is the same handler used when the server is listening.
func (s *Server) HTTPHandler() http.Handler {
	return s.router
}

// SyncAuth loads JWKS from Quarterdeck and initializes JWT verification.
// Production does this inside [Server.Serve]; tests that drive [Server.HTTPHandler]
// without starting Serve must call SyncAuth before hitting authenticated routes.
func (s *Server) SyncAuth() error {
	return s.auth.Sync()
}

//=============================================================================
// Task route reload helpers (used by routes_test.go)
//=============================================================================

// NewTaskRouteTestServer creates a minimal server for task route reload tests.
func NewTaskRouteTestServer(conf config.Config) *Server {
	return &Server{conf: conf}
}

// ReloadTaskRoutes exposes task route reload behavior to external server tests.
func ReloadTaskRoutes(s *Server) error {
	return s.reloadTaskRoutes()
}

// SetTaskZIPPath updates the task fixture archive path for tests.
func SetTaskZIPPath(s *Server, path string) {
	s.conf.Tasks.LoaderPath = path
}

// TaskRouteDispatch returns the current task route dispatch map for tests.
func TaskRouteDispatch(s *Server) map[string]horizon.Handler {
	return s.taskRouteDispatch
}
