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
	"go.rtnl.ai/endeavor/pkg/horizon"
	serverhorizon "go.rtnl.ai/endeavor/pkg/server/horizon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/gimlet/csrf"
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

// AddCSRFForTest adds a valid CSRF reference cookie and header to req.
func (s *Server) AddCSRFForTest(req *http.Request) error {
	token, err := s.csrf.GenerateCSRFToken()
	if err != nil {
		return err
	}

	names := csrf.Namespace{
		Cookie:          csrf.Cookie,
		ReferenceCookie: csrf.ReferenceCookie,
		Header:          csrf.Header,
	}
	if namespacer, ok := s.csrf.(csrf.Namespacer); ok {
		names = namespacer.Namespace()
	}
	req.AddCookie(&http.Cookie{Name: names.ReferenceCookie, Value: token})
	req.Header.Set(names.Header, token)
	return nil
}

// NewHorizonRouteTestServer creates a minimal server for route registration tests.
func NewHorizonRouteTestServer() *Server {
	return &Server{
		router:       gin.New(),
		authHandlers: []gin.HandlerFunc{func(c *gin.Context) { c.Next() }},
	}
}

// RegisterHorizonRoutes exposes Horizon route registration to external tests.
func RegisterHorizonRoutes(s *Server) error {
	return s.registerHorizonRoutes()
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
func WriteTaskResultForTest(c *gin.Context, result *horizon.Result) *errors.HTTPError {
	return writeTaskResult(c, result)
}

// SetReleaseExecutor replaces release execution for HTTP integration tests.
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
func TaskRouteDispatch(s *Server) map[string]serverhorizon.Handler {
	return s.taskRouteDispatch
}
