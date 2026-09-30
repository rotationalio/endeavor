package server_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/archive"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/gimlet/auth/authtest"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
	"go.rtnl.ai/gimlet/logger"
)

// TestHorizonAPIRequiresAuth verifies a same-origin POST without a Bearer
// token reaches route authentication and is rejected.
func TestHorizonAPIRequiresAuth(t *testing.T) {
	// Clean up global and logger state before and after test execution.
	t.Cleanup(config.Reset)
	t.Cleanup(func() { mcp.Shutdown() })
	t.Cleanup(daikon.Shutdown)
	conftest.LoadEnv(t)
	t.Cleanup(logger.ResetLogger)
	logger.Discard()

	// Set Gin to test mode to avoid noisy output.
	gin.SetMode(gin.TestMode)

	// Start a new test Quarterdeck (auth) server.
	authSrv := authtest.New(t)

	// Create a temporary Horizon task archive zip containing a "probe-task".
	zipPath := filepath.Join(t.TempDir(), "tasks.zip")
	require.NoError(t, writeTaskRouteFixture(zipPath, "probe-task"))

	// Prepare, mark, and install a test config with the fake auth server and test archive.
	conf := conftest.Unmarked()
	conf.Auth.QuarterdeckURL = authSrv.URL().String()
	conf.Auth.Audience = authtest.Audience
	conf.Blobs.URI = "file://" + t.TempDir()
	conf.Coffer.Enabled = false
	conf.Coffer.Keys = nil
	conf.Tasks.EnableLoader = true
	conf.Tasks.LoaderPath = zipPath

	marked, err := conf.Mark()
	require.NoError(t, err)
	require.NoError(t, config.Set(marked))

	// Start the test server and sync the ephemeral Quarterdeck key for the test auth.
	s, err := server.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Shutdown() })
	require.NoError(t, s.SyncAuth())

	// Craft a POST request to /api/tasks/probe-task, but without a Bearer token (no Authorization header).
	req := httptest.NewRequest(http.MethodPost, "/api/tasks/probe-task", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	rec := httptest.NewRecorder()
	s.HTTPHandler().ServeHTTP(rec, req)

	// Expect the request is rejected as unauthorized.
	require.Equal(t, http.StatusUnauthorized, rec.Code, "Horizon /api without Bearer must be rejected")
}

// TestReloadTaskRoutesDoesNotSwapOnBadArchive verifies reload failures keep old routes.
func TestReloadTaskRoutesDoesNotSwapOnBadArchive(t *testing.T) {
	// Clean up config state after test.
	t.Cleanup(config.Reset)

	// Get a test config and set it.
	conf := conftest.Config()
	require.NoError(t, config.Set(conf))

	// Write a valid task archive ("good.zip") containing "old-task".
	goodPath := filepath.Join(t.TempDir(), "good.zip")
	require.NoError(t, writeTaskRouteFixture(goodPath, "old-task"))

	// Create a new test server and set the archive path.
	s := server.NewTaskRouteTestServer(conf)
	server.SetTaskZIPPath(s, goodPath)

	// Load the good archive and ensure the route exists.
	require.NoError(t, server.ReloadTaskRoutes(s))
	require.Contains(t, server.TaskRouteDispatch(s), "tasks/old-task")

	// Write an invalid (corrupt) zip archive ("bad.zip").
	badPath := filepath.Join(t.TempDir(), "bad.zip")
	require.NoError(t, os.WriteFile(badPath, []byte("not a zip"), 0600))

	// Swap to the invalid zip and ensure reload fails,
	// but previous routes ("old-task") remain available.
	server.SetTaskZIPPath(s, badPath)
	require.Error(t, server.ReloadTaskRoutes(s))
	require.Contains(t, server.TaskRouteDispatch(s), "tasks/old-task")
}

// TestReloadTaskRoutesRejectsTaskWithoutModalities verifies malformed task
// definitions are rejected before their routes become available.
func TestReloadTaskRoutesRejectsTaskWithoutModalities(t *testing.T) {
	conf := conftest.Config()
	require.NoError(t, config.Set(conf))
	t.Cleanup(config.Reset)

	badPath := filepath.Join(t.TempDir(), "missing-modalities.zip")
	out, err := archive.Open(badPath, archive.ModeWrite)
	require.NoError(t, err)
	require.NoError(t, out.Task(&horizon.Task{Slug: "missing-modalities"}))
	require.NoError(t, out.Close())

	s := server.NewTaskRouteTestServer(conf)
	server.SetTaskZIPPath(s, badPath)

	require.ErrorContains(t, server.ReloadTaskRoutes(s), "task modalities are required")
}

// writeTaskRouteFixture writes a minimal Horizon task archive to path.
func writeTaskRouteFixture(path, slug string) error {
	out, err := archive.Open(path, archive.ModeWrite)
	if err != nil {
		return err
	}

	if err = out.Task(&horizon.Task{
		Slug:       slug,
		Modalities: &horizon.Modalities{},
	}); err != nil {
		_ = out.Close()
		return err
	}

	return out.Close()
}
