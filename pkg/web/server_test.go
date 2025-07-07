package web_test

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store/kv"
	kvmock "github.com/rotationalio/endeavor/pkg/store/kv/mock"
	"github.com/rotationalio/endeavor/pkg/store/sql"
	"github.com/rotationalio/endeavor/pkg/store/sql/mock"
	"github.com/rotationalio/endeavor/pkg/tasks"
	taskmock "github.com/rotationalio/endeavor/pkg/tasks/mock"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type serverTestSuite struct {
	suite.Suite
	conf      config.Config
	srv       *web.Server
	client    api.Client
	store     sql.Store
	documents kv.Store
	tasks     tasks.AsyncTaskClient
}

func TestServer(t *testing.T) {
	suite.Run(t, new(serverTestSuite))
}

func setupSQLStore() (sql.Store, error) {
	// Create a new in-memory store for testing
	store, err := sql.Open("mock:///")
	if err != nil {
		return nil, err
	}
	return store, nil
}

func setupKVStore() (kv.Store, error) {
	// Create a new in-memory key-value store for testing
	store, err := kv.Open("mock:///")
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

func (s *serverTestSuite) getMockTasks() *taskmock.AsyncTaskClient {
	// Get the mock tasks client from the server
	if tasks, ok := s.tasks.(*taskmock.AsyncTaskClient); ok {
		return tasks
	}
	s.Fail("tasks client is not a mock client")
	return nil
}

func (s *serverTestSuite) getMockDocumentStore() *kvmock.Store {
	// Get the mock document store from the server
	if store, ok := s.documents.(*kvmock.Store); ok {
		return store
	}
	s.Fail("documents store is not a mock store")
	return nil
}

func (s *serverTestSuite) stopTasks() {
	s.srv.StopTaskManager()
}

func (s *serverTestSuite) restartTasks() {
	s.srv.ResetTaskManager()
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
		Tasks: config.TaskConfig{
			AppName:      "endeavor",
			BrokerURL:    "mock://",
			BackendURL:   "mock://",
			NumWorkers:   1,
			TaskInterval: 1 * time.Second,
		},
	}
	s.store, err = setupSQLStore()
	s.Require().NoError(err, "could not create store")

	s.documents, err = setupKVStore()
	s.Require().NoError(err, "could not create documents store")

	s.tasks, err = tasks.New(s.conf.Tasks)
	s.Require().NoError(err, "could not create task client")

	s.srv, err = web.New(s.conf, s.store, s.documents, s.tasks)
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
