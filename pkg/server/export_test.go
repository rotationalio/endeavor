package server

// Test-only entry points for the server package. This file is compiled only by `go test`,
// so symbols defined here cannot leak into production builds.

import (
	"net/http"
	"testing"

	"go.rtnl.ai/endeavor/pkg/config"
	horizon "go.rtnl.ai/endeavor/pkg/horizon/handler"
	"go.rtnl.ai/endeavor/pkg/store"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
)

//=============================================================================
// Types and Constants
//=============================================================================

// TestOption mutates a [Server] after [New] returns.
type TestOption func(*Server)

//=============================================================================
// NewForTest Entry Point
//=============================================================================

// NewForTest calls [New] and applies opts to monkey-patch the returned [Server].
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
// Accessors
//=============================================================================

// Store returns the underlying [store.Store] for tests to wire mock callbacks.
func (s *Server) Store() store.Store {
	return s.store
}

// Storev2 returns the underlying storev2 [storev2.Store] for tests.
func (s *Server) Storev2() *storev2.Store {
	return s.storev2
}

// HTTPHandler returns the root [http.Handler] (the [gin.Engine]) for in-process tests.
func (s *Server) HTTPHandler() http.Handler {
	return s.router
}

//=============================================================================
// Auth
//=============================================================================

// SyncAuth loads JWKS from Quarterdeck and initializes JWT verification.
func (s *Server) SyncAuth() error {
	return s.auth.Sync()
}

//=============================================================================
// Store Configuration
//=============================================================================

// WithStorev2 replaces the server's storev2 instance (closing the previous one).
func WithStorev2(st *storev2.Store) TestOption {
	return func(s *Server) {
		if s.storev2 != nil {
			_ = s.storev2.Close()
		}
		s.storev2 = st
	}
}

// SwapStorev2ForTest replaces storev2 without closing the previous backend.
func (s *Server) SwapStorev2ForTest(st *storev2.Store) {
	s.storev2 = st
}

//=============================================================================
// Task Route Reload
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
