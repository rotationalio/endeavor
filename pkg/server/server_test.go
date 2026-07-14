//go:build legacy_v1

// FIXME: (v2-store) retained legacy server test harness until v2-only equivalent lands.

package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	mockv2 "go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/x/rlog"
)

type serverTestSuite struct {
	suite.Suite
	conf          config.Config
	srv           *server.Server
	client        api.Client
	auth          *authtest.Server
	mockv2Backend *mockv2.Store
}

func TestServer(t *testing.T) {
	ts := &serverTestSuite{
		Suite: suite.Suite{},
	}

	suite.Run(t, ts)
}

// func (s *serverTestSuite) resetStore() {
// 	// Reset the store to its initial state
// 	if s.srv != nil {
// 		store := s.srv.GetStore()
// 		if store != nil {
// 			switch db := store.(type) {
// 			case *mock.Store:
// 				db.Reset()
// 			default:
// 				s.FailNowf("could not reset mock store", "unexpected store type: %T", db)
// 			}
// 		}
// 	}
// }

// func (s *serverTestSuite) stopTasks() {
// 	if s.srv != nil {
// 		s.srv.StopTasks()
// 	}
// }

// func (s *serverTestSuite) resetTasks() {
// 	if s.srv != nil {
// 		s.NoError(s.srv.ResetTasks())
// 	}
// }

// func (s *serverTestSuite) getMockStore() *mock.Store {
// 	// Get the mock store from the server in order to set fixtures
// 	if store, ok := s.srv.GetStore().(*mock.Store); ok && store != nil {
// 		return store
// 	}
// 	s.FailNow("store is not a mock store or is not initialized")
// 	return nil
// }

// func (s *serverTestSuite) getMockInference() *infmock.Client {
// 	// Get the mock inference client from the server
// 	if inference, ok := s.srv.GetInference().(*infmock.Client); ok && inference != nil {
// 		return inference
// 	}
// 	s.FailNow("inference client is not a mock client or is not initialized")
// 	return nil
// }

func (s *serverTestSuite) SetupSuite() {
	s.T().Cleanup(config.Reset)
	s.T().Cleanup(logger.ResetLogger)

	// Setup the server in test mode
	gin.SetMode(gin.TestMode)

	// Create a new authtest server
	s.auth = authtest.New(s.T())
	s.conf = conftest.Config()
	s.conf.LogLevel = rlog.LevelDecoder(rlog.LevelDebug)
	s.conf.Auth.QuarterdeckURL = s.auth.URL().String()
	s.conf.Auth.Audience = authtest.Audience
	s.conf.Blobs.URI = "file://" + s.T().TempDir()
	s.Require().NoError(config.Set(s.conf), "error while setting config")

	mockStore, mockBackend, err := storev2.OpenMock("mock:///")
	s.Require().NoError(err, "could not open mock storev2")
	s.mockv2Backend = mockBackend
	s.srv = server.NewForTest(s.T(), server.WithStore(mockStore))

	// Reset logger after call to New (which modifies logger telemetry)
	logger.Testing(s.T())

	if m, ok := s.srv.Store().(*mock.Store); ok {
		m.PatchCallbacks(func(m *mock.Store) {
			m.OnListIntegrations = func(_ context.Context, _ *models.ULIDCursor) (*models.IntegrationsPage, error) {
				return &models.IntegrationsPage{}, nil
			}
		})
	}

	go s.srv.Serve()
	time.Sleep(500 * time.Millisecond) // Give the server a moment to start

	accessToken, err := s.auth.CreateAccessToken(&auth.Claims{})
	s.NoError(err, "could not create access token")

	s.client, err = api.New("http://localhost:8080", api.WithAccessToken(accessToken))
	s.NoError(err, "could not create http client")
}

func (s *serverTestSuite) TearDownSuite() {
	if s.srv == nil {
		return
	}

	config.Reset()
	mcp.Shutdown()
	if m, ok := s.srv.Store().(*mock.Store); ok {
		m.PatchCallbacks(func(m *mock.Store) {
			m.OnListIntegrations = func(_ context.Context, _ *models.ULIDCursor) (*models.IntegrationsPage, error) {
				return &models.IntegrationsPage{}, nil
			}
		})
	}
	s.srv.StopTasksTestMode()
	s.NoError(s.srv.Shutdown(), "could not shutdown web server")
}

func (s *serverTestSuite) CheckStatusCode(err error, code int) {
	s.Error(err, "expected an error")

	serr, ok := err.(*api.StatusError)
	s.True(ok, "expected error to be a status error")

	s.Equal(code, serr.StatusCode, "unexpected status code")
}

func (s *serverTestSuite) CheckStatusMessage(err error, code int, message string) {
	s.Error(err, "expected an error")

	serr, ok := err.(*api.StatusError)
	s.True(ok, "expected error to be a status error")

	s.Equal(code, serr.StatusCode, "unexpected status code")
	s.Equal(message, serr.Reply.Error, "unexpected status message")
}
