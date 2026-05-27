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
		// Coffer is disabled in the default test config so [server.New] does not
		// require seeded coffer_keys rows. Tests that exercise coffer set Enabled=true
		// and call [coffer.SeedKeys] (Postgres) or [coffer.WireMockKeys] (mock).
		Coffer: config.CofferConfig{Enabled: false},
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

// dotEnvKeysForTests is the allowlist of .env keys [LoadEnv] may set. Omitted on purpose:
// ENDEAVOR_DATABASE_URL, ENDEAVOR_COFFER_*, ENDEAVOR_BLOBS_URI, task loader paths, etc.,
// so tests do not point at the dev app database or mutate coffer configuration.
var dotEnvKeysForTests = []string{
	"ENDEAVOR_TEST_ADMIN_URL",
	"ENDEAVOR_INFERENCE_API_KEY",
	"ENDEAVOR_INFERENCE_ENDPOINT_URL",
}

// LoadEnv sets ENDEAVOR_STATIC_ROOT and applies [dotEnvKeysForTests] from the repository
// root .env when present. CI may set the same variables in the workflow environment.
func LoadEnv(t *testing.T) {
	t.Helper()
	os.Setenv("ENDEAVOR_STATIC_ROOT", StaticDir())
	loadDotEnvKeys(t)
}

// loadDotEnvKeys reads .env and sets only [dotEnvKeysForTests] in the process environment.
func loadDotEnvKeys(t *testing.T) {
	t.Helper()
	envPath := filepath.Join(ModuleRoot(t), ".env")
	m, err := godotenv.Read(envPath)
	if err != nil {
		if os.IsNotExist(err) {
			t.Logf("conftest: no .env at %s; using process environment", envPath)
			return
		}
		t.Logf("conftest: could not read .env at %s: %v", envPath, err)
		return
	}
	var loaded []string
	for _, key := range dotEnvKeysForTests {
		if v := strings.TrimSpace(m[key]); v != "" {
			os.Setenv(key, v)
			loaded = append(loaded, key)
		}
	}
	if len(loaded) == 0 {
		t.Logf("conftest: .env at %s has none of %v (see .env.template)", envPath, dotEnvKeysForTests)
		return
	}
	t.Logf("conftest: loaded from %s: %s", envPath, strings.Join(loaded, ", "))
}

// EnvVar returns the value of the environment variable with the given name, trimmed.
// ok is false when unset or whitespace-only. Call [LoadEnv] first to apply [dotEnvKeysForTests].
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
		t.Fatalf("this test needs %s set in the environment (export it locally or set in CI)", name)
	}
	return value
}

// DatabaseURL returns ENDEAVOR_DATABASE_URL if set in the process environment.
// [LoadEnv] does not load this key from .env; use [OpenTestDB] for Postgres tests.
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

// InstallConfig calls [LoadEnv], builds config from [Unmarked], optionally sets databaseURL
// (e.g. from [OpenTestDB]; empty keeps the mock database URL), then [config.Set] with cleanup.
func InstallConfig(t *testing.T, databaseURL string) {
	t.Helper()
	LoadEnv(t)
	c := Unmarked()
	if databaseURL != "" {
		c.DatabaseURL = databaseURL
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

// OpenRouterAPIKey returns ENDEAVOR_INFERENCE_API_KEY when set ([LoadEnv] may load it from .env).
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

// OpenRouterEndpointURL returns ENDEAVOR_INFERENCE_ENDPOINT_URL when set ([LoadEnv] may load it from .env).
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
