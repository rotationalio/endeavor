package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/logger"
)

type serverTestSuite struct {
	suite.Suite
	conf   config.Config
	srv    *server.Server
	client api.Client
	auth   *authtest.Server
}

func TestServer(t *testing.T) {
	logger.Discard()
	t.Cleanup(logger.ResetLogger)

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
	// Setup the server in test mode
	gin.SetMode(gin.TestMode)

	// Create a new authtest server
	s.auth = authtest.New(s.T())

	conf := config.Config{
		Mode:         gin.TestMode,
		BindAddr:     ":8080",
		Origin:       "http://localhost:8080",
		AllowOrigins: []string{"http://localhost:8080"},
		DatabaseURL:  "mock:///",
		Static: config.StaticConfig{
			Serve: true,
			Root:  "../web/static",
			URL:   "/static",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: s.auth.URL().String(),
			Audience:       authtest.Audience,
		},
		CSRF: config.CSRFConfig{
			CookieTTL: 15 * time.Minute,
			Secret:    "",
		},
		Inference: config.InferenceConfig{
			EndpointURL: "mock://",
			APIKey:      "apikey",
		},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8000/",
			Timeout: 150 * time.Second,
		},
		Radish: config.RadishConfig{
			Workers:   1,
			QueueSize: 0,
		},
		MCP: config.MCPConfig{
			RefreshControllerInterval:  1 * time.Minute,
			IntegrationRefreshInterval: 1 * time.Second,
		},
		Blobs: blobs.Config{
			URI: "file://" + s.T().TempDir(),
		},
	}

	var err error
	s.conf, err = conf.Mark()
	s.NoError(err, "could not mark config as processed")

	s.srv, err = server.New(s.conf)
	s.NoError(err, "could not create web server")

	if m, ok := s.srv.Store().(*mock.Store); ok {
		m.PatchCallbacks(func(m *mock.Store) {
			m.OnListIntegrations = func(_ context.Context, _ *models.ULIDCursor) (*models.IntegrationsPage, error) {
				return &models.IntegrationsPage{}, nil
			}
		})
	}

	go s.srv.Serve()
	time.Sleep(100 * time.Millisecond) // Give the server a moment to start

	accessToken, err := s.auth.CreateAccessToken(&auth.Claims{})
	s.NoError(err, "could not create access token")

	s.client, err = api.New("http://localhost:8080", api.WithAccessToken(accessToken))
	s.NoError(err, "could not create http client")
}

func (s *serverTestSuite) TearDownSuite() {
	if s.srv == nil {
		return
	}
	mcp.Shutdown()
	if m, ok := s.srv.Store().(*mock.Store); ok {
		m.PatchCallbacks(func(m *mock.Store) {
			m.OnListIntegrations = func(_ context.Context, _ *models.ULIDCursor) (*models.IntegrationsPage, error) {
				return &models.IntegrationsPage{}, nil
			}
		})
	}
	s.srv.StopTasks()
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
