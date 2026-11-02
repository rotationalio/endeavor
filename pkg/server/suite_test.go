package server_test

// Shared harness for server integration tests (JSON API, HTML pages, status).

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/authtest"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
	"go.rtnl.ai/gimlet/logger"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// ServerTestSuite
//=============================================================================

// ServerTestSuite is the shared harness for server integration tests. Uses a
// DatabaseSuite-backed primary store plus a mock store backend for tests that
// require non-standard store behavior.
type ServerTestSuite struct {
	tsuite.DatabaseSuite

	Srv         *server.Server
	HTTPServer  *httptest.Server
	Auth        *authtest.Server
	Token       string
	DBStore     *store.Store
	MockStore   *store.Store
	MockBackend *mock.Store
	Cfg         config.Config
}

// TestServerTestSuite runs server integration tests.
func TestServerTestSuite(t *testing.T) {
	conftest.RunSuites(t, conftest.SuiteDefaults(), func(provider string) suite.TestingSuite {
		s := &ServerTestSuite{}
		conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
		return s
	})
}

// --- Suite Lifecycle ---

// SetupSuite starts authtest Quarterdeck, opens suite-backed and mock store backends, and wires the server.
func (s *ServerTestSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()
	s.T().Cleanup(config.Reset)
	s.T().Cleanup(logger.ResetLogger)

	gin.SetMode(gin.TestMode)
	s.Auth = authtest.New(s.T())

	s.Cfg = conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{
		Configure: func(conf *config.Config) {
			conf.BindAddr = "127.0.0.1:0"
			conf.Origin = "http://127.0.0.1"
			conf.AllowOrigins = []string{"http://127.0.0.1", "https://app.example.com", "https://untrusted.example.com"}
			conf.CSRF.ExpectedOrigins = []string{"https://app.example.com"}
			conf.Auth.QuarterdeckURL = s.Auth.URL().String()
			conf.Auth.Audience = authtest.Audience
			conf.Blobs.URI = "file://" + s.T().TempDir()
			conf.MCP.Server.Enabled = true
			conf.MCP.Server.AllowWrites = true
			conf.MCP.Server.AllowDestructive = true
			conf.Coffer.Enabled = false
			conf.Coffer.Keys = nil
		},
	})

	var err error
	s.MockStore, s.MockBackend, err = store.OpenMock("mock:///")
	s.Require().NoError(err)

	dsnCopy := s.DSN()
	s.DBStore, err = store.Open((&dsnCopy).String())
	s.Require().NoError(err)

	s.Srv = server.NewForTest(s.T(), server.WithStore(s.DBStore))
	s.Require().NoError(s.Srv.SyncAuth())
	logger.Discard()

	s.HTTPServer = httptest.NewServer(s.Srv.HTTPHandler())
	s.T().Cleanup(s.HTTPServer.Close)

	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, ulid.Make())
	token, err := s.Auth.CreateAccessToken(claims)
	s.Require().NoError(err)
	s.Token = token
}

// TearDownSuite closes store backends opened for the suite.
func (s *ServerTestSuite) TearDownSuite() {
	if s.HTTPServer != nil {
		s.HTTPServer.Close()
		s.HTTPServer = nil
	}
	if s.Srv != nil {
		_ = s.Srv.Shutdown()
	}
	if s.DBStore != nil {
		_ = s.DBStore.Close()
		s.DBStore = nil
	}
	if s.MockStore != nil {
		_ = s.MockStore.Close()
		s.MockStore = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

// SetupTest resets the suite database and mock callbacks, and wires the server to the primary store.
func (s *ServerTestSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	// DatabaseSuite truncates the database between tests, so recreate Endeavor's
	// production default environment before loading fixtures. Otherwise the
	// fixture environment can become the default and its release rows collide
	// with tests that seed their own releases.
	s.Require().NoError(s.DBStore.EnsureEnvironment())
	conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.DBStore, s.Cfg, conftest.SuiteDefaults())

	s.usePrimaryStore()

	if s.MockBackend != nil {
		s.MockBackend.Reset()
	}
}

// --- Store Configuration ---

// usePrimaryStore wires the server to the suite's DB-backed store.
func (s *ServerTestSuite) usePrimaryStore() {
	s.Srv.SwapStorev2ForTest(s.DBStore)
}

// --- HTTP Request Helpers ---

// Request sends an authenticated JSON API request through the test server handler.
func (s *ServerTestSuite) Request(method, path string, body any) *httptest.ResponseRecorder {
	return s.requestOpts(method, path, body, true)
}

// RequestUnauth sends a request without credentials but with same-origin browser metadata so route authentication remains observable.
func (s *ServerTestSuite) RequestUnauth(method, path string, body any) *httptest.ResponseRecorder {
	return s.requestOpts(method, path, body, false)
}

// RequestRaw sends a request with a pre-encoded body and optional bearer auth.
func (s *ServerTestSuite) RequestRaw(method, path, contentType string, body []byte, auth bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if auth {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	} else {
		req.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)
	return rec
}

// requestOpts is the shared request implementation for authenticated and unauthenticated calls.
func (s *ServerTestSuite) requestOpts(method, path string, body any, auth bool) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		s.Require().NoError(err)
		reader = bytes.NewReader(data)
	}

	req := httptest.NewRequest(method, path, reader)
	if auth {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	} else {
		req.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)
	return rec
}

// NewCookieClient returns an HTTP client with a cookie jar for HTML page tests.
func (s *ServerTestSuite) NewCookieClient() *http.Client {
	jar, err := cookiejar.New(nil)
	s.Require().NoError(err)
	return &http.Client{Jar: jar, Timeout: 30 * time.Second}
}

// PageGet issues an authenticated GET against the suite HTTP server (cookie-aware).
func (s *ServerTestSuite) PageGet(client *http.Client, path string) *http.Response {
	s.T().Helper()
	req, err := http.NewRequest(http.MethodGet, s.HTTPServer.URL+path, nil)
	s.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	resp, err := client.Do(req)
	s.Require().NoError(err, "GET %s", path)
	return resp
}

// --- Response Helpers ---

// DecodeJSON unmarshals a response recorder body into out.
func (s *ServerTestSuite) DecodeJSON(rec *httptest.ResponseRecorder, out any) {
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), out))
}

// --- Assertion Helpers ---

func (s *ServerTestSuite) Equal(expected, actual any, msgAndArgs ...any) bool {
	s.Require().Equal(expected, actual, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) NotEqual(expected, actual any, msgAndArgs ...any) bool {
	s.Require().NotEqual(expected, actual, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) True(value bool, msgAndArgs ...any) bool {
	s.Require().True(value, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) False(value bool, msgAndArgs ...any) bool {
	s.Require().False(value, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) Len(object any, length int, msgAndArgs ...any) bool {
	s.Require().Len(object, length, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) NotNil(object any, msgAndArgs ...any) bool {
	s.Require().NotNil(object, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) Nil(object any, msgAndArgs ...any) bool {
	s.Require().Nil(object, msgAndArgs...)
	return true
}

func (s *ServerTestSuite) NotEmpty(object any, msgAndArgs ...any) bool {
	s.Require().NotEmpty(object, msgAndArgs...)
	return true
}

// AssertAPIError checks the HTTP status and top-level API error message.
func (s *ServerTestSuite) AssertAPIError(rec *httptest.ResponseRecorder, code int, message string) {
	s.Require().Equal(code, rec.Code)
	var rep api.Reply
	s.DecodeJSON(rec, &rep)
	s.Require().False(rep.Success)
	s.Require().Equal(message, rep.Error)
}

// AssertValidationDetail checks a 422 response exposes the expected number of field errors.
func (s *ServerTestSuite) AssertValidationDetail(rec *httptest.ResponseRecorder, detailLen int) {
	s.Require().Equal(http.StatusUnprocessableEntity, rec.Code)
	var rep api.Reply
	s.DecodeJSON(rec, &rep)
	s.Require().False(rep.Success)
	s.Require().Len(rep.ErrorDetail, detailLen)
}
