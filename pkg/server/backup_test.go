// Package server_test contains integration tests for backup download: feature flag, happy path, and headers.
package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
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
	loadIntegrationEnv(t)
	dsn := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsn == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}

	// Setup: quiet global logger for gin + httptest noise.
	logger.Discard()
	t.Cleanup(logger.ResetLogger)

	gin.SetMode(gin.TestMode)
	authSrv := authtest.New(t)

	// Setup: minimal server config with backup API disabled first.
	tmpBlobs := t.TempDir()
	conf := config.Config{
		Mode:         gin.TestMode,
		BindAddr:     "localhost:0",
		Origin:       "http://localhost:8080",
		AllowOrigins: []string{"http://localhost:8080"},
		DatabaseURL:  dsn,
		Static: config.StaticConfig{
			Serve: false,
			Root:  filepath.Join("..", "web", "static"),
			URL:   "https://cdn.example.com/static/",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: authSrv.URL().String(),
			Audience:       authtest.Audience,
		},
		CSRF: config.CSRFConfig{CookieTTL: 15 * time.Minute, Secret: ""},
		Inference: config.InferenceConfig{
			EndpointURL: "mock://",
			APIKey:      "apikey",
		},
		Radish: config.RadishConfig{Workers: 1, QueueSize: 0},
		MCP:    config.MCPConfig{RefreshControllerInterval: time.Minute, IntegrationRefreshInterval: time.Second},
		Blobs:  blobs.Config{URI: "file://" + tmpBlobs},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8000/",
			Timeout: 150 * time.Second,
		},
		Backup: config.BackupConfig{EnableAPI: false},
	}
	var err error
	conf, err = conf.Mark()
	require.NoError(t, err)

	s, err := server.New(conf)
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
	conf2 := conf
	conf2.Backup.EnableAPI = true
	conf2, err = conf2.Mark()
	require.NoError(t, err)
	s2, err := server.New(conf2)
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

//===========================================================================
// Helper Functions
//===========================================================================

// loadIntegrationEnv sets static root and tries to load the repo-root .env before reading
// ENDEAVOR_DATABASE_URL. Loading is best effort: if .env is missing or unreadable, we log and
// continue so the test can rely on the outer environment or skip when the DSN is still empty.
func loadIntegrationEnv(t *testing.T) {
	t.Helper()
	_ = os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join("..", "..", "pkg", "web", "static"))
	if err := godotenv.Load(filepath.Join("..", "..", ".env")); err != nil {
		t.Logf("could not load .env: %v", err)
	}
}
