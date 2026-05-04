package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/logger"
)

func (s *serverTestSuite) TestStatus() {
	require := s.Require()
	rep, err := s.client.Status(context.Background())
	require.NoError(err, "could not execute client request")
	require.NotEmpty(rep, "expected a complete status reply")
	require.Equal("ok", rep.Status, "expected status to be ok")
	require.NotEmpty(rep.Uptime, "expected some value for uptime")
	require.NotEmpty(rep.Version, "expected some value for version")

	// Ensure when server is stopping we get back a stopping status
	s.srv.Unhealthy()
	defer s.srv.Healthy()

	rep, err = s.client.Status(context.Background())
	require.NoError(err, "could not execute client request")
	require.Equal("unhealthy", rep.Status, "expected status to be ok")
	require.NotEmpty(rep.Uptime, "expected some value for uptime")
	require.NotEmpty(rep.Version, "expected some value for version")
}

func TestAvailableMaintenance(t *testing.T) {
	// This is a long running test, skip if in short mode
	if testing.Short() {
		t.Skip("skipping long running test in short mode")
	}

	// Create an authtest server to mock authentication
	auth := authtest.New(t)

	// Create a server in maintenance mode and test the Available middleware
	conf, err := config.Config{
		Maintenance:  true,
		BindAddr:     "127.0.0.1:0",
		Mode:         gin.TestMode,
		AllowOrigins: []string{"http://localhost:3000"},
		DatabaseURL:  "mock:///endeavor.db",
		Origin:       "http://localhost:3000",
		Static: config.StaticConfig{
			Serve: true,
			Root:  "../web/static",
			URL:   "/static",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: auth.URL().String(),
			Audience:       "http://localhost:3000",
		},
		CSRF: config.CSRFConfig{
			CookieTTL: time.Hour,
		},
		Inference: config.InferenceConfig{
			EndpointURL: "http://localhost:3002",
		},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8000/",
			Timeout: 150 * time.Second,
		},
		Radish: config.RadishConfig{
			Workers: 1,
		},
		MCP: config.MCPConfig{
			RefreshControllerInterval:  1 * time.Minute,
			IntegrationRefreshInterval: 1 * time.Second,
		},
		Blobs: blobs.Config{
			URI: "file://" + t.TempDir(),
		},
	}.Mark()
	require.NoError(t, err, "could not create valid configuration for maintenance mode")

	srv, err := server.New(conf)
	require.NoError(t, err, "could not create server in maintenance mode")

	// mcp.Start queues a refresh controller that lists integrations; stub the mock store
	// like [serverTestSuite.SetupSuite] so the background task does not panic.
	if m, ok := srv.Store().(*mock.Store); ok {
		m.PatchCallbacks(func(m *mock.Store) {
			m.OnListIntegrations = func(_ context.Context, _ *models.ULIDCursor) (*models.IntegrationsPage, error) {
				return &models.IntegrationsPage{}, nil
			}
		})
	}

	logger.Discard()
	t.Cleanup(logger.ResetLogger)

	// Note: There must be no failure point between the creation of the logger cleanup
	// function and the creation of the server goroutine and its cleanup function.
	// Otherwise, the tests will hang and it will be unclear where the failure
	// originated.

	go srv.Serve()
	t.Cleanup(func() {
		srv.Shutdown()
	})

	// Wait for 500ms to ensure the API server starts up
	// TODO: Implement a more robust wait mechanism
	time.Sleep(500 * time.Millisecond)

	// Expect that we get a 503 in maintenance mode for any RPC query
	req, err := http.NewRequest(http.MethodGet, srv.URL(), nil)
	require.NoError(t, err, "could not create http request")
	rep, err := http.DefaultClient.Do(req)
	require.NoError(t, err, "could not execute http request with default client")
	require.Equal(t, http.StatusServiceUnavailable, rep.StatusCode, "expected status unavailable from maintenance mode server")

	// We expect a JSON response from the server
	status := &api.StatusReply{}
	err = json.NewDecoder(rep.Body).Decode(status)
	require.NoError(t, err, "could not decode JSON body from response")

	require.Equal(t, "maintenance", status.Status)
	require.NotEmpty(t, status.Uptime)
	require.NotEmpty(t, status.Version)
}
