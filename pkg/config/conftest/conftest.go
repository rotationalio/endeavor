package conftest

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/secure"
)

// Returns an unmarked, unprocessed config that should be valid for testing purposes.
func Unmarked() config.Config {
	return config.Config{
		Mode:         gin.TestMode,
		BindAddr:     ":8080",
		Origin:       "http://localhost:8080",
		AllowOrigins: []string{"http://localhost:8080"},
		DatabaseURL:  "mock:///",
		Static: config.StaticConfig{
			Serve: true,
			Root:  StaticDir(),
			URL:   "/static",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: "http://localhost:8888",
			Audience:       authtest.Audience,
		},
		CSRF: config.CSRFConfig{
			CookieTTL: 15 * time.Minute,
			Secret:    "",
		},
		Secure: secure.Config{
			ContentTypeNosniff:      false,
			CrossOriginOpenerPolicy: "noopener-allow-popups",
			ReferrerPolicy:          "same-origin",
			ContentSecurityPolicy: secure.CSPDirectives{
				DefaultSrc: []string{"http:"},
			},
		},
		Inference: config.InferenceConfig{
			EndpointURL: "mock://",
			APIKey:      "apikey",
		},
		Horizon: config.HorizonConfig{
			RendererCacheSize: 4,
		},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8080/",
			Timeout: 150 * time.Second,
		},
		Radish: config.RadishConfig{
			Workers:   1,
			QueueSize: 0,
		},
		MCP: config.MCPConfig{
			RefreshControllerInterval:  time.Minute,
			IntegrationRefreshInterval: time.Second,
		},
		Blobs: blobs.Config{
			URI: "file:///tmp/blobs",
		},
	}
}

// Returns a minimal, valid config for testing purposes. Where required configuration
// not set using testing values, the defaults from the config definition are used.
// As possible, mock configuration values are used such as mock database stores, etc.
//
// NOTE: this config is not suitable for production use and should only be used for testing.
func Config() config.Config {
	// Mark the config as processed to ensure it is valid for testing purposes.
	var (
		conf config.Config
		err  error
	)

	if conf, err = Unmarked().Mark(); err != nil {
		panic(fmt.Errorf("could not mark conftest config: %w", err))
	}
	return conf
}

func StaticDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "../../web/static")
}

// ModuleRoot returns the absolute path to the repository root (the directory containing go.mod)
// by walking at most five parent directories from this file's location. It does not depend on
// the process working directory. [LoadEnv] uses it to locate the repo-root `.env` file.
func ModuleRoot(t *testing.T) string {
	// Helper: marks this function as a test helper so its failures are properly reported.
	t.Helper()

	// Use runtime.Caller to get the path of this file.
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Logf("conftest: runtime.Caller(0) failed while resolving module root")
		t.Fatal("conftest: cannot resolve module root")
	}

	// Get the absolute path to the directory containing this file.
	conftestDir, err := filepath.Abs(filepath.Dir(filename))
	if err != nil {
		t.Logf("conftest: filepath.Abs(%q): %v", filepath.Dir(filename), err)
		t.Fatalf("conftest: cannot resolve module root")
	}

	// Start searching from the conftest directory upward (up to 5 levels).
	cur := conftestDir
	for range 5 {
		modPath := filepath.Join(cur, "go.mod")
		if _, statErr := os.Stat(modPath); statErr == nil {
			// Found go.mod; log and return as module root.
			t.Logf("conftest: module root %q (walked from %q)", cur, conftestDir)
			return cur
		}

		// Move up to the parent directory.
		parent := filepath.Dir(cur)
		if parent == cur {
			// Reached filesystem root, stop searching.
			break
		}
		cur = parent
	}

	// go.mod was not found within 5 levels.
	t.Logf("conftest: no go.mod within 5 parent directories of %q", conftestDir)
	t.Fatalf("conftest: module root not found (expected go.mod within 5 parents of pkg/config/conftest)")
	return ""
}

// LoadEnv sets ENDEAVOR_STATIC_ROOT to [StaticDir] and best-effort loads the repository root
// `.env` (via [ModuleRoot]) so integration tests can pick up ENDEAVOR_DATABASE_URL and related
// variables. Missing `.env` or a bad path is not fatal; tests may still use variables already in
// the process environment.
func LoadEnv(t *testing.T) {
	t.Helper()
	_ = os.Setenv("ENDEAVOR_STATIC_ROOT", StaticDir()) // ensure static root is set

	root := ModuleRoot(t)
	envPath := filepath.Join(root, ".env")

	// Ensure .env exists and is readable.
	if _, err := os.Stat(envPath); err != nil {
		t.Logf("conftest: no .env at %s (%v); using process env only", envPath, err)
		return
	}

	// Load .env if present
	if err := godotenv.Load(envPath); err != nil {
		t.Logf("conftest: could not load .env from %s: %v", envPath, err)
	} else {
		t.Logf("conftest: loaded .env from %s", envPath)
	}
}

// DatabaseURLFromEnv returns [config.Config.DatabaseURL]'s env source (ENDEAVOR_DATABASE_URL),
// trimmed. ok is false when unset or whitespace-only. It does not load `.env`;
// call [LoadEnv] first when tests should honor the repository `.env`.
func DatabaseURLFromEnv() (url string, ok bool) {
	s := strings.TrimSpace(os.Getenv("ENDEAVOR_DATABASE_URL"))
	if s == "" {
		return "", false
	}
	return s, true
}

// RequireDatabaseURL returns [DatabaseURLFromEnv]'s URL or fails the test immediately.
// Integration tests that need a live database should skip under [testing.Short] and call this
// when not short, so missing configuration surfaces as a failure instead of a silent skip.
func RequireDatabaseURL(t *testing.T) string {
	t.Helper()
	url, ok := DatabaseURLFromEnv()
	if !ok {
		t.Logf("conftest: ENDEAVOR_DATABASE_URL is unset or whitespace-only (call [LoadEnv] first if the value should come from .env)")
		t.Fatalf("this test needs ENDEAVOR_DATABASE_URL set to a reachable database (e.g. export it or add it to .env); run `go test -short ./...` to skip integration tests")
	}
	return url
}
