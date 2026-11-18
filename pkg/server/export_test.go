package server

// Test-only entry points for the server package. This file is compiled only by `go test`,
// so symbols defined here cannot leak into production builds.

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/blobs"
	bmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/mcp"
	mcpserver "go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	mcpstore "go.rtnl.ai/endeavor/pkg/store/mcp/adapter"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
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
	initialStore := s.store
	for _, opt := range opts {
		opt(s)
	}
	tb.Cleanup(func() {
		mcpserver.Shutdown()
		if initialStore != nil && initialStore != s.store {
			_ = initialStore.Close()
		}
	})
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

// Exposes release error adaptation without publishing it in the production API.
func ReleaseOperationErrorForTest(s *Server, err error, message string) *errors.HTTPError {
	return s.releaseOperationError(err, message)
}

// StoreMultipartFileForTest exposes multipart file storage to external tests.
func StoreMultipartFileForTest(ctx context.Context, s *Server, header *multipart.FileHeader) (*models.Media, error) {
	return s.storeMultipartFile(ctx, header)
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
		toolClients, err := mcpstore.NewToolClients(storage, nil)
		if err != nil {
			panic(err)
		}
		toolService, err := mcp.NewToolService(storage, toolClients)
		if err != nil {
			panic(err)
		}
		b := bmock.New()
		b.OnPut = func(ctx context.Context, src io.Reader) (uri string, err error) {
			return "mock://" + ulid.Make().String(), nil
		}
		if err := gyro.Init(st, b, gyro.MCPDependencies{
			Selections: storage,
			Tools:      toolService,
			Usage:      storage,
		}); err != nil {
			panic(err)
		}

		// MCP routes are already mounted by New and still reference its store, so
		// keep that store open until the test server is cleaned up.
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
