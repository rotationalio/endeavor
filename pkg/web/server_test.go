package web_test

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/config"
	infmock "github.com/rotationalio/endeavor/pkg/inference/mock"
	kvmock "github.com/rotationalio/endeavor/pkg/store/kv/mock"
	"github.com/rotationalio/endeavor/pkg/store/sql/mock"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type serverTestSuite struct {
	suite.Suite
	conf   config.Config
	srv    *web.Server
	client api.Client
}

func TestServer(t *testing.T) {
	suite.Run(t, new(serverTestSuite))
}

func (s *serverTestSuite) resetStore() {
	// Reset the store to its initial state
	if s.srv != nil {
		switch v := s.srv.GetStore().(type) {
		case *mock.Store:
			v.Reset()
		default:
			s.Fail("unexpected store type: %T", v)
		}
	}
}

func (s *serverTestSuite) stopTasks() {
	if s.srv != nil {
		s.srv.StopTasks()
	}
}

func (s *serverTestSuite) resetTasks() {
	if s.srv != nil {
		s.NoError(s.srv.ResetTasks())
	}
}

func (s *serverTestSuite) getMockStore() *mock.Store {
	// Get the mock store from the server in order to set fixtures
	if store, ok := s.srv.GetStore().(*mock.Store); ok {
		return store
	}
	s.Fail("store is not a mock store")
	return nil
}

func (s *serverTestSuite) getMockDocumentStore() *kvmock.Store {
	// Get the mock document store from the server
	if store, ok := s.srv.GetDocuments().(*kvmock.Store); ok {
		return store
	}
	s.Fail("documents store is not a mock store")
	return nil
}

func (s *serverTestSuite) getMockInference() *infmock.Client {
	// Get the mock inference client from the server
	if inference, ok := s.srv.GetInference().(*infmock.Client); ok {
		return inference
	}
	s.Fail("inference client is not a mock client")
	return nil
}

func (s *serverTestSuite) SetupSuite() {
	// Setup the server in test mode
	gin.SetMode(gin.TestMode)

	var err error
	s.conf = config.Config{
		Mode: gin.TestMode,
		Web: config.WebConfig{
			Enabled:    true,
			BindAddr:   ":8080",
			Origin:     "http://localhost:8080",
			APIEnabled: true,
		},
		DatabaseURL:  "mock:///",
		DocumentsURL: "mock:///",
		Inference: config.InferenceConfig{
			EndpointURL: "mock://",
			APIKey:      "apikey",
		},
		Radish: config.RadishConfig{
			Workers:   1,
			QueueSize: 0,
		},
	}

	s.srv, err = web.New(s.conf)
	s.Require().NoError(err, "could not create web server")

	err = s.srv.Serve(nil)
	s.Require().NoError(err, "could not serve web server")

	s.client, err = api.New(s.srv.URL())
	s.Require().NoError(err, "could not create http client")
}

func (s *serverTestSuite) TearDownSuite() {
	if s.srv != nil {
		err := s.srv.Shutdown()
		s.Require().NoError(err, "could not shutdown web server")
	}
}

func CheckStatusCode(t *testing.T, err error, code int) {
	require.Error(t, err, "expected an error")

	serr, ok := err.(*api.StatusError)
	require.True(t, ok, "expected error to be a status error")

	require.Equal(t, code, serr.StatusCode, "unexpected status code")
}

func CheckStatusMessage(t *testing.T, err error, code int, message string) {
	require.Error(t, err, "expected an error")

	serr, ok := err.(*api.StatusError)
	require.True(t, ok, "expected error to be a status error")

	require.Equal(t, code, serr.StatusCode, "unexpected status code")
	require.Equal(t, message, serr.Reply.Error, "unexpected status message")
}
