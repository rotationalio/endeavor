//go:build legacy_v1

// FIXME: (v2-store) retained legacy status tests until v2-only harness is complete.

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
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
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
	t.Cleanup(config.Reset)
	t.Cleanup(func() { mcp.Shutdown() })

	// This is a long running test, skip if in short mode
	if testing.Short() {
		t.Skip("skipping long running test in short mode")
	}

	gin.SetMode(gin.TestMode)
	authSrv := authtest.New(t)

	// Create a server in maintenance mode and test the Available middleware
	conf := conftest.Config()
	conf.Maintenance = true
	conf.BindAddr = "127.0.0.1:0"
	conf.Auth.QuarterdeckURL = authSrv.URL().String()
	conf.Auth.Audience = authtest.Audience
	conf.Blobs.URI = "file://" + t.TempDir()
	require.NoError(t, config.Set(conf), "error while setting config")

	srv, err := server.New()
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
		srv.StopTasksTestMode()
		_ = srv.Shutdown()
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
