package web_test

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gocelery/gocelery"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store"
	"github.com/rotationalio/endeavor/pkg/store/mock"
	"github.com/rotationalio/endeavor/pkg/tasks"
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
	store  store.Store
	tasks  *gocelery.CeleryClient
}

func TestServer(t *testing.T) {
	suite.Run(t, new(serverTestSuite))
}

func setupStore() (store.Store, error) {
	// Create a new in-memory store for testing
	store, err := store.Open("mock:///")
	if err != nil {
		return nil, err
	}
	return store, nil
}

func (s *serverTestSuite) resetStore() {
	// Reset the store to its initial state
	if s.srv != nil {
		switch v := s.store.(type) {
		case *mock.Store:
			v.Reset()
		default:
			s.Fail("unexpected store type: %T", v)
		}
	}
}

func (s *serverTestSuite) getMockStore() *mock.Store {
	// Get the mock store from the server in order to set fixtures
	if store, ok := s.store.(*mock.Store); ok {
		return store
	}
	s.Fail("store is not a mock store")
	return nil
}

func (s *serverTestSuite) SetupSuite() {
	// Setup the server in test mode
	gin.SetMode(gin.TestMode)

	var err error
	s.conf = config.Config{
		Web: config.WebConfig{
			Enabled:    true,
			BindAddr:   ":8080",
			Origin:     "http://localhost:8080",
			APIEnabled: true,
		},
		Tasks: config.TaskConfig{
			BrokerURL:  "mock://",
			BackendURL: "mock://",
			NumWorkers: 1,
		},
	}
	s.store, err = setupStore()
	s.Require().NoError(err, "could not create store")

	s.tasks, err = tasks.New(s.conf.Tasks)
	s.Require().NoError(err, "could not create task client")

	s.srv, err = web.New(s.conf, s.store, s.tasks)
	s.Require().NoError(err, "could not create server")

	err = s.srv.Serve(nil)
	s.Require().NoError(err, "could not start web server")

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
