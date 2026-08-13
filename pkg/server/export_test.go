package server

// Test-only entry points for the server package. This file is compiled only by `go test`,
// so symbols defined here cannot leak into production builds.

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server/horizon"
	"go.rtnl.ai/endeavor/pkg/store"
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

// Store returns the underlying database store for tests.
func (s *Server) Store() *store.Store {
	return s.store
}

// HTTPHandler returns the root [http.Handler] (the [gin.Engine]) for in-process tests.
func (s *Server) HTTPHandler() http.Handler {
	return s.router
}

// Routes returns the registered routes for server integration tests.
func (s *Server) Routes() []gin.RouteInfo {
	return s.router.Routes()
}

// ShouldScheduleExperimentForTest exposes experiment scheduling decisions to external tests.
func ShouldScheduleExperimentForTest(previous, current enum.ExperimentStatus) bool {
	return shouldScheduleExperiment(previous, current)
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

// WithStore replaces the server store instance (closing the previous one).
func WithStore(st *store.Store) TestOption {
	return func(s *Server) {
		if s.store != nil {
			_ = s.store.Close()
		}
		s.store = st
	}
}

// SwapStorev2ForTest replaces the store without closing the previous backend.
func (s *Server) SwapStorev2ForTest(st *store.Store) {
	s.store = st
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
	return s.reloadHorizonLoaderRoutes()
}

// SetTaskZIPPath updates the task fixture archive path for tests.
func SetTaskZIPPath(s *Server, path string) {
	s.conf.Tasks.LoaderPath = path
}

// TaskRouteDispatch returns the current task route dispatch map for tests.
func TaskRouteDispatch(s *Server) map[string]horizon.Handler {
	return s.taskRouteDispatch
}
