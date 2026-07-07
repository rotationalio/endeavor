package server_test

// Shared harness for JSON APIv2 server integration tests.

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// API v2 Suite
//=============================================================================

// v2APISuite is the shared harness for JSON APIv2 server integration tests. Uses
// a sqlite storev2 backend for most tests and a mock storev2 backend for tests
// that require non-standard store behavior.
type v2APISuite struct {
	suite.Suite

	Srv         *server.Server
	Auth        *authtest.Server
	Token       string
	SQLiteStore *store.Store
	MockStore   *store.Store
	MockBackend *mock.Store

	dbDir      string
	sqlitePath string
}

// TestV2APISuite runs APIv2 server integration tests.
func TestV2APISuite(t *testing.T) {
	suite.Run(t, new(v2APISuite))
}

// --- Suite Lifecycle ---

// SetupSuite starts authtest Quarterdeck, opens sqlite and mock storev2 backends, and wires the server.
func (s *v2APISuite) SetupSuite() {
	s.T().Cleanup(config.Reset)
	s.T().Cleanup(logger.ResetLogger)

	gin.SetMode(gin.TestMode)
	s.Auth = authtest.New(s.T())

	conf := conftest.Config()
	conf.BindAddr = "127.0.0.1:0"
	conf.Auth.QuarterdeckURL = s.Auth.URL().String()
	conf.Auth.Audience = authtest.Audience
	conf.Blobs.URI = "file://" + s.T().TempDir()
	s.Require().NoError(config.Set(conf))

	s.dbDir = s.T().TempDir()
	s.sqlitePath = filepath.Join(s.dbDir, "store.db")

	var err error
	s.MockStore, s.MockBackend, err = store.OpenMock("mock:///")
	s.Require().NoError(err)

	s.SQLiteStore, err = s.openSQLite()
	s.Require().NoError(err)

	s.Srv = server.NewForTest(s.T(), server.WithStorev2(s.SQLiteStore))
	s.Require().NoError(s.Srv.SyncAuth())
	logger.Testing(s.T())

	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, ulid.Make())
	token, err := s.Auth.CreateAccessToken(claims)
	s.Require().NoError(err)
	s.Token = token
}

// TearDownSuite closes store backends opened for the suite.
func (s *v2APISuite) TearDownSuite() {
	if s.SQLiteStore != nil {
		_ = s.SQLiteStore.Close()
		s.SQLiteStore = nil
	}
	if s.MockStore != nil {
		_ = s.MockStore.Close()
		s.MockStore = nil
	}
}

// SetupTest resets the sqlite database and mock callbacks, and wires the server to sqlite.
func (s *v2APISuite) SetupTest() {
	if s.SQLiteStore != nil {
		_ = s.SQLiteStore.Close()
		s.SQLiteStore = nil
	}

	var err error
	s.SQLiteStore, err = s.openSQLite()
	s.Require().NoError(err)
	s.useSQLite()

	if s.MockBackend != nil {
		s.MockBackend.Reset()
	}
}

// --- Store Configuration ---

// useMock wires the server to the mock storev2 backend after applying cbSetter
// to stub callbacks. The server is restored to sqlite after the test finishes.
func (s *v2APISuite) useMock(cbSetter func(*mock.Store)) {
	s.Require().NotNil(s.MockBackend)
	s.MockBackend.Reset()
	cbSetter(s.MockBackend)
	s.Srv.SwapStorev2ForTest(s.MockStore)
	s.T().Cleanup(func() {
		if s.MockBackend != nil {
			s.MockBackend.Reset()
		}
		s.useSQLite()
	})
}

// useSQLite wires the server to the sqlite storev2 backend.
func (s *v2APISuite) useSQLite() {
	s.Srv.SwapStorev2ForTest(s.SQLiteStore)
}

// openSQLite opens a fresh sqlite storev2 database file for the current test.
func (s *v2APISuite) openSQLite() (*store.Store, error) {
	_ = os.Remove(s.sqlitePath)
	return store.Open(sqliteDSN(s.sqlitePath))
}

// sqliteDSN builds a storev2 sqlite connection string for path.
func sqliteDSN(path string) string {
	return "sqlite3:///" + filepath.ToSlash(path)
}

// --- HTTP Request Helpers ---

// Request sends an authenticated JSON APIv2 request through the test server handler.
func (s *v2APISuite) Request(method, path string, body any) *httptest.ResponseRecorder {
	return s.requestOpts(method, path, body, true)
}

// RequestUnauth sends a request without an Authorization header.
func (s *v2APISuite) RequestUnauth(method, path string, body any) *httptest.ResponseRecorder {
	return s.requestOpts(method, path, body, false)
}

// RequestRaw sends a request with a pre-encoded body and optional bearer auth.
func (s *v2APISuite) RequestRaw(method, path, contentType string, body []byte, auth bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if auth {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)
	return rec
}

// requestOpts is the shared request implementation for authenticated and unauthenticated calls.
func (s *v2APISuite) requestOpts(method, path string, body any, auth bool) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		s.Require().NoError(err)
		reader = bytes.NewReader(data)
	}

	req := httptest.NewRequest(method, path, reader)
	if auth {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)
	return rec
}

// Set a specific user ID for the tests
func (s *v2APISuite) setAuthUser(userID ulid.ULID) {
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, userID)
	token, err := s.Auth.CreateAccessToken(claims)
	s.Require().NoError(err)
	s.Token = token
}

// --- Response Helpers ---

// DecodeJSON unmarshals a response recorder body into out.
func (s *v2APISuite) DecodeJSON(rec *httptest.ResponseRecorder, out any) {
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), out))
}

// --- Assertion Helpers ---

// Equal wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) Equal(expected, actual any, msgAndArgs ...any) bool {
	s.Require().Equal(expected, actual, msgAndArgs...)
	return true
}

// NotEqual wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) NotEqual(expected, actual any, msgAndArgs ...any) bool {
	s.Require().NotEqual(expected, actual, msgAndArgs...)
	return true
}

// True wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) True(value bool, msgAndArgs ...any) bool {
	s.Require().True(value, msgAndArgs...)
	return true
}

// False wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) False(value bool, msgAndArgs ...any) bool {
	s.Require().False(value, msgAndArgs...)
	return true
}

// Len wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) Len(object any, length int, msgAndArgs ...any) bool {
	s.Require().Len(object, length, msgAndArgs...)
	return true
}

// NotNil wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) NotNil(object any, msgAndArgs ...any) bool {
	s.Require().NotNil(object, msgAndArgs...)
	return true
}

// Nil wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) Nil(object any, msgAndArgs ...any) bool {
	s.Require().Nil(object, msgAndArgs...)
	return true
}

// NotEmpty wraps require semantics for all v2 suite assertions.
func (s *v2APISuite) NotEmpty(object any, msgAndArgs ...any) bool {
	s.Require().NotEmpty(object, msgAndArgs...)
	return true
}

// AssertAPIError checks the HTTP status and top-level APIv2 error message.
func (s *v2APISuite) AssertAPIError(rec *httptest.ResponseRecorder, code int, message string) {
	s.Require().Equal(code, rec.Code)
	var rep api.Reply
	s.DecodeJSON(rec, &rep)
	s.Require().False(rep.Success)
	s.Require().Equal(message, rep.Error)
}

// AssertValidationDetail checks a 422 response exposes the expected number of field errors.
func (s *v2APISuite) AssertValidationDetail(rec *httptest.ResponseRecorder, detailLen int) {
	s.Require().Equal(http.StatusUnprocessableEntity, rec.Code)
	var rep api.Reply
	s.DecodeJSON(rec, &rep)
	s.Require().False(rep.Success)
	s.Require().Len(rep.ErrorDetail, detailLen)
}

//=============================================================================
// Constants
//=============================================================================

// invalidIDMessage is the standard APIv2 reply when a path id is not a valid ULID.
const invalidIDMessage = "could not parse object ID"

//=============================================================================
// Helper Functions
//=============================================================================

// mustCreatePayload marshals an API resource into a create-request body, omitting read-only fields.
func mustCreatePayload(in any, omit ...string) map[string]any {
	data, err := json.Marshal(in)
	if err != nil {
		panic(err)
	}
	var out map[string]any
	if err = json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	for _, key := range omit {
		delete(out, key)
	}
	return out
}

// TODO: staticcheck reports these as unused, but they may be useful in the future,
// so this small skipped test keeps staticcheck happy.
func TestKeepAsUsed(t *testing.T) {
	t.Skip("TODO: staticcheck reports these as unused, but they may be useful in the future, so this small skipped test keeps staticcheck happy")

	suite := v2APISuite{}
	suite.useMock(nil)
	suite.setAuthUser(ulid.Make())
	_ = invalidIDMessage
	mustCreatePayload(nil)
}
