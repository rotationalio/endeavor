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

// TestCofferKeyHex is a 32-byte hex-encoded coffer password for generation 1 in tests.
const TestCofferKeyHex = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

// TestCofferKey2Hex is a distinct 32-byte hex password for coffer generation 2 in tests.
const TestCofferKey2Hex = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

// TestCofferKey3Hex is a distinct 32-byte hex password for coffer generation 3 in tests.
const TestCofferKey3Hex = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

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
		Coffer: config.CofferConfig{
			Keys: map[int]config.CofferPassword{
				1: config.CofferPassword(TestCofferKeyHex),
			},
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
func ModuleRoot(t *testing.T) (rootDir string) {
	// Helper: marks this function as a test helper so its failures are properly reported.
	t.Helper()

	// Use runtime.Caller to get the path of this file.
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Logf("conftest: runtime.Caller(0) failed while resolving module root")
		t.Fatal("conftest: cannot resolve module root")
		return
	}

	// Get the absolute path to the root directory relative to this file.
	// NOTE: if conftest.go is moved, this may need to be updated.
	rootDir = filepath.Join(filepath.Dir(filename), "..", "..", "..")

	var err error
	if rootDir, err = filepath.Abs(rootDir); err != nil {
		t.Logf("conftest: filepath.Abs(%q): %v", rootDir, err)
		t.Fatalf("conftest: cannot resolve module root")
		return
	}

	// Check to ensure that the root directory contains a go.mod file.
	if _, err := os.Stat(filepath.Join(rootDir, "go.mod")); err != nil {
		t.Logf("conftest: no go.mod at %s (%v)", rootDir, err)
		t.Fatalf("conftest: cannot resolve module root")
		return
	}

	return rootDir
}

// LoadEnv sets ENDEAVOR_STATIC_ROOT to [StaticDir] and best-effort loads the repository root
// `.env` (via [ModuleRoot]) so integration tests can pick up ENDEAVOR_DATABASE_URL and related
// variables. Missing `.env` or a bad path is not fatal; tests may still use variables already in
// the process environment.
func LoadEnv(t *testing.T) {
	t.Helper()

	// Ensure static root is set before loading the .env file so that it is correctly
	// configured for the pkg/web/static directory.
	// NOTE: this will mean that the static root in the .env file is ignored.
	os.Setenv("ENDEAVOR_STATIC_ROOT", StaticDir())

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

// LoadEnv returns the value of the environment variable with the given name, trimmed.
// ok is false when unset or whitespace-only. It does not load `.env`.
func EnvVar(name string) (value string, ok bool) {
	value = strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", false
	}
	return value, true
}

// RequireEnvVar returns the value of the environment variable with the given name or
// fails the test immediately if it is unset or whitespace-only.
func RequireEnvVar(t *testing.T, name string) string {
	t.Helper()
	value, ok := EnvVar(name)
	if !ok {
		t.Logf("conftest: %s is unset or whitespace-only", name)
		t.Fatalf("this test needs %s set to a valid value (e.g. export it or add it to .env)", name)
	}
	return value
}

// DatabaseURL returns [config.Config.DatabaseURL]'s env source (ENDEAVOR_DATABASE_URL),
// trimmed. ok is false when unset or whitespace-only. It does not load `.env`;
// call [LoadEnv] first when tests should honor the repository `.env`.
func DatabaseURL() (url string, ok bool) {
	return EnvVar("ENDEAVOR_DATABASE_URL")
}

// RequireDatabaseURL returns [DatabaseURL]'s URL or fails the test immediately.
// Integration tests that need a live database should skip under [testing.Short] and call this
// when not short, so missing configuration surfaces as a failure instead of a silent skip.
func RequireDatabaseURL(t *testing.T) string {
	t.Helper()
	return RequireEnvVar(t, "ENDEAVOR_DATABASE_URL")
}

// InstallGlobalConfig calls [LoadEnv], builds config from [Unmarked] (coffer, telemetry defaults,
// mock inference/blobs, etc.), overlays [DatabaseURL] from the environment when set so Postgres
// integration tests keep their DSN, then [config.Set] that marked config and registers [config.Reset]
// on cleanup. Use at the start of tests that trigger [config.MustGet] / [config.Get] so globals
// match [Config] properly for testing purposes.
func InstallGlobalConfig(t *testing.T) {
	t.Helper()
	LoadEnv(t)
	c := Unmarked()
	if u, ok := DatabaseURL(); ok {
		c.DatabaseURL = u
	}
	marked, err := c.Mark()
	if err != nil {
		t.Fatalf("conftest: mark config: %v", err)
	}
	if err := config.Set(marked); err != nil {
		t.Fatalf("conftest: config.Set: %v", err)
	}
	t.Cleanup(config.Reset)
}

// OpenRouterAPIKey returns [config.Config.Inference.APIKey]'s env source (ENDEAVOR_INFERENCE_API_KEY),
// trimmed. ok is false when unset or whitespace-only. It does not load `.env`;
// call [LoadEnv] first when tests should honor the repository `.env`.
func OpenRouterAPIKey() (key string, ok bool) {
	return EnvVar("ENDEAVOR_INFERENCE_API_KEY")
}

// RequireOpenRouterAPIKey returns [OpenRouterAPIKey]'s API key or fails the test immediately.
// Integration tests that need a live OpenRouter API key should skip under [testing.Short] and call this
// when not short, so missing configuration surfaces as a failure instead of a silent skip.
func RequireOpenRouterAPIKey(t *testing.T) string {
	t.Helper()
	return RequireEnvVar(t, "ENDEAVOR_INFERENCE_API_KEY")
}

// OpenRouterEndpointURL returns [config.Config.Inference.EndpointURL]'s env source (ENDEAVOR_INFERENCE_ENDPOINT_URL),
// trimmed. ok is false when unset or whitespace-only. It does not load `.env`;
// call [LoadEnv] first when tests should honor the repository `.env`.
func OpenRouterEndpointURL() (url string, ok bool) {
	return EnvVar("ENDEAVOR_INFERENCE_ENDPOINT_URL")
}

// RequireOpenRouterEndpointURL returns [OpenRouterEndpointURL]'s endpoint URL or fails the test immediately.
// Integration tests that need a live OpenRouter endpoint URL should skip under [testing.Short] and call this
// when not short, so missing configuration surfaces as a failure instead of a silent skip.
func RequireOpenRouterEndpointURL(t *testing.T) string {
	t.Helper()
	return RequireEnvVar(t, "ENDEAVOR_INFERENCE_ENDPOINT_URL")
}
