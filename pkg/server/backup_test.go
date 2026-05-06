// Package server_test contains integration tests for backup download: feature flag, happy path, and headers.
package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/logger"
)

// TestDownloadBackup_integration hits GET /v1/backup with the API disabled then enabled against a real database.
func TestDownloadBackup_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}

	conftest.LoadEnv(t)

	// Setup: quiet global logger for gin + httptest noise.
	logger.Discard()
	t.Cleanup(logger.ResetLogger)
	t.Cleanup(config.Reset)

	gin.SetMode(gin.TestMode)
	authSrv := authtest.New(t)

	tmpBlobs := t.TempDir()
	conf := conftest.Unmarked()
	if u, ok := conftest.DatabaseURLFromEnv(); ok {
		conf.DatabaseURL = u
	}
	conf.BindAddr = "127.0.0.1:0"
	conf.Auth.QuarterdeckURL = authSrv.URL().String()
	conf.Auth.Audience = authtest.Audience
	conf.Blobs.URI = "file://" + tmpBlobs
	conf.Backup.EnableAPI = false
	marked, err := conf.Mark()
	require.NoError(t, err)
	// TODO: remove the postgres check once we have decoupled the backup API from the database implementation.
	if marked.DatabaseURL == "" || strings.HasPrefix(marked.DatabaseURL, "mock:") ||
		!(strings.HasPrefix(marked.DatabaseURL, "postgres://") || strings.HasPrefix(marked.DatabaseURL, "postgresql://")) {
		t.Fatalf("TestDownloadBackup_integration currently requires Postgres at ENDEAVOR_DATABASE_URL (got %q); use `go test -short` to skip integration tests until backup supports other backends", marked.DatabaseURL)
	}
	require.NoError(t, config.Set(marked))

	s, err := server.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Shutdown() })

	token, err := authSrv.CreateAccessToken(&auth.Claims{})
	require.NoError(t, err)

	// Act + assert: route must not exist when Backup.EnableAPI is false.
	req := httptest.NewRequest(http.MethodGet, "/v1/backup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.HTTPHandler().ServeHTTP(rec, req)
	require.Equal(t, http.StatusNotFound, rec.Code, "backup route must be absent when disabled")

	// Setup: second server with backup API enabled.
	conf2 := marked
	conf2.Backup.EnableAPI = true
	require.NoError(t, config.Set(conf2))
	s2, err := server.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = s2.Shutdown() })
	require.NoError(t, s2.SyncAuth(), "JWKS sync required when using HTTPHandler without Serve")

	// Act + assert: streaming ZIP with octet-stream + attachment filename conventions.
	req2 := httptest.NewRequest(http.MethodGet, "/v1/backup", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	s2.HTTPHandler().ServeHTTP(rec2, req2)
	require.Equal(t, http.StatusOK, rec2.Code)
	require.Equal(t, "application/octet-stream", rec2.Header().Get("Content-Type"))
	cd := rec2.Header().Get("Content-Disposition")
	require.Contains(t, cd, "attachment")
	require.Contains(t, cd, "endeavor-backup-")
	require.Contains(t, cd, ".endb.zip")

	// Assert: body looks like a ZIP local header (PK signature).
	body := rec2.Body.Bytes()
	require.Greater(t, len(body), 4)
	require.Equal(t, byte('P'), body[0])
	require.Equal(t, byte('K'), body[1])
}
