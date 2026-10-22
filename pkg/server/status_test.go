package server_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	tstore "go.rtnl.ai/tidal/store"
)

// Verifies that the server responds with a 503 in maintenance mode
func TestAvailableMaintenance(t *testing.T) {
	t.Cleanup(config.Reset)
	t.Cleanup(func() { mcp.Shutdown() })

	if testing.Short() {
		t.Skip("skipping long running test in short mode")
	}

	gin.SetMode(gin.TestMode)
	authSrv := authtest.New(t)

	conf := conftest.Config()
	conf.Maintenance = true
	conf.BindAddr = "127.0.0.1:0"
	conf.Auth.QuarterdeckURL = authSrv.URL().String()
	conf.Auth.Audience = authtest.Audience
	conf.Blobs.URI = "file://" + t.TempDir()
	conf.Coffer.Enabled = false
	conf.Coffer.Keys = nil
	require.NoError(t, config.Set(conf))

	mockStore, mockBackend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	mockBackend.OnListIntegrations = func(_ filter.ListFilter) (tidal.Cursor[*models.Integration], error) {
		return tstore.Empty[*models.Integration](nil), nil
	}
	mockBackend.OnListReleases = func(filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		return tstore.Empty[*models.Release](nil), nil
	}

	srv := server.NewForTest(t, server.WithStore(mockStore))
	require.NoError(t, srv.SyncAuth())

	logger.Discard()
	t.Cleanup(logger.ResetLogger)

	go srv.Serve()
	t.Cleanup(func() {
		srv.StopTasksTestMode()
		_ = srv.Shutdown()
	})

	time.Sleep(500 * time.Millisecond)

	req, err := http.NewRequest(http.MethodGet, srv.URL().String(), nil)
	require.NoError(t, err)
	rep, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusServiceUnavailable, rep.StatusCode)

	status := &api.StatusReply{}
	err = json.NewDecoder(rep.Body).Decode(status)
	require.NoError(t, err)
	require.Equal(t, "maintenance", status.Status)
	require.NotEmpty(t, status.Uptime)
	require.NotEmpty(t, status.Version)
}
