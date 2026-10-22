package server

// Test-only entry points for the server package. This file is compiled only by `go test`,
// so symbols defined here cannot leak into production builds.

import (
	"context"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/store"
	mcpstore "go.rtnl.ai/endeavor/pkg/store/mcp/adapter"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/task"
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

// NewHorizonRouteTestServer creates a minimal server for route registration tests.
func NewHorizonRouteTestServer() (*Server, error) {
	s := &Server{
		router:      gin.New(),
		authHandler: func(c *gin.Context) { c.Next() },
	}
	if err := s.registerHorizonRoutes(); err != nil {
		return nil, err
	}
	return s, nil
}

// DeployedReleaseRoutesForTest exposes the prepared release route set to external tests.
func DeployedReleaseRoutesForTest(ctx context.Context, s *Server) (map[string]*task.Task, error) {
	return s.deployedReleaseRoutes(ctx)
}

// LoadHorizonRoutesForTest exposes startup route hydration to external tests.
func LoadHorizonRoutesForTest(ctx context.Context, s *Server) error {
	return s.loadHorizonRoutes(ctx)
}

// NewHandlerTestServer creates a minimal server for release handler tests.
func NewHandlerTestServer(st *store.Store, blobs blobs.Store) *Server {
	return &Server{store: st, blobs: blobs}
}

// StoreMultipartFileForTest exposes multipart file storage to external tests.
func StoreMultipartFileForTest(ctx context.Context, s *Server, header *multipart.FileHeader) (*models.Media, error) {
	return s.storeMultipartFile(ctx, header)
}

// WriteTaskResultForTest exposes task result writing to external tests.
func WriteTaskResultForTest(c *gin.Context, result *task.Output) *errors.HTTPError {
	return writeTaskResult(c, result)
}

// SetReleaseExecutor replaces release execution for HTTP integration tests.
// TODO(HorizonHandler): Remove this setter when tests use the mounted Horizon
// handler and register mock providers on the shared Horizon instance.
func SetReleaseExecutor(s *Server, executor ReleaseExecutor) {
	s.releaseExecutor = executor
}

// Routes returns the registered routes for server integration tests.
func (s *Server) Routes() []gin.RouteInfo {
	return s.router.Routes()
}

// ShouldScheduleExperimentForTest exposes experiment scheduling decisions to external tests.
func ShouldScheduleExperimentForTest(previous, current enum.ExperimentStatus) bool {
	return shouldScheduleExperiment(previous, current)
}

// ExperimentStatusIsPollingForTest exposes whether an experiment status should keep polling.
func ExperimentStatusIsPollingForTest(status enum.ExperimentStatus) bool {
	return experimentStatusIsPolling(status)
}

//=============================================================================
// Auth
//=============================================================================

// SyncAuth loads JWKS from Quarterdeck and initializes JWT verification.
func (s *Server) SyncAuth() error {
	return s.auth.Sync()
}

// DisableOAuthForTest temporarily disables OAuth lookups for handler tests
// whose behavior does not depend on the OAuth runtime.
func DisableOAuthForTest(s *Server) func() {
	manager := s.oauth
	s.oauth = nil
	return func() {
		s.oauth = manager
	}
}

//=============================================================================
// Store Configuration
//=============================================================================

// WithStore replaces the server and Gyro stores for tests.
func WithStore(st *store.Store) TestOption {
	return func(s *Server) {
		storage := mcpstore.New(st)
		if err := gyro.Init(st, gyro.MCPDependencies{Selections: storage, Usage: storage}); err != nil {
			panic(err)
		}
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
