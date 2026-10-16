// Package conftest centralizes test setup for configuration and database-backed suites.
//
// For DB-backed tests, the intended flow is:
//
//  1. Choose providers in [TestSuiteOptions] and run with [RunSuites].
//  2. In SetupSuite, call [PrepareTestConfig] after DatabaseSuite.SetupSuite().
//  3. Open your store using the suite DSN.
//  4. In SetupTest, call [SetupSuiteData] when tests need base refs and/or seeded coffer keys.
//
// For DatabaseSuite lifecycle details (SetupSuite/SetupTest/TearDownSuite), see
// go.rtnl.ai/tidal/suite docs.
//
// The example below shows one complete suite and one real test method that will run.
//
//	func TestMySuite(t *testing.T) {
//		opts := conftest.SuiteDefaults()
//		opts.Providers = []string{conftest.ProviderSQLite}
//
//		conftest.RunSuites(t, opts, func(provider string) suite.TestingSuite {
//			s := &mySuite{}
//			conftest.ConfigureSuite(t, &s.DatabaseSuite, provider)
//			return s
//		})
//	}
//
//	type mySuite struct {
//		tsuite.DatabaseSuite
//		Store *storev2.Store
//		Cfg   config.Config
//	}
//
//	func (s *mySuite) SetupSuite() {
//		s.DatabaseSuite.SetupSuite()
//		s.Cfg = conftest.PrepareTestConfig(s.T(), &s.DatabaseSuite, conftest.TestConfigOptions{})
//
//		dsnCopy := s.DSN()
//		var err error
//		s.Store, err = storev2.Open((&dsnCopy).String())
//		require.NoError(s.T(), err)
//	}
//
//	func (s *mySuite) SetupTest() {
//		s.DatabaseSuite.SetupTest()
//		conftest.SetupSuiteData(s.T(), &s.DatabaseSuite, s.Store, s.Cfg, conftest.SuiteDefaults())
//	}
//
//	func (s *mySuite) TestHealthcheck() {
//		s.Require().NotNil(s.Store)
//	}
//
// Run only this suite locally:
//
//	go test ./pkg/yourpkg -run TestMySuite -v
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
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/images"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/secure"
	horizon "go.rtnl.ai/horizon/config"
	"go.rtnl.ai/radish/backoff"
	tsuite "go.rtnl.ai/tidal/suite"
)

// ---------------------------------------------------------------------------
// Public types
// ---------------------------------------------------------------------------

// TestConfigOptions controls how conftest prepares config for DB-backed suites.
type TestConfigOptions struct {
	// Configure mutates the default conftest config before config.Set.
	Configure func(*config.Config)
}

// ---------------------------------------------------------------------------
// Public configuration API
// ---------------------------------------------------------------------------

// Unmarked returns an unprocessed config with test-safe defaults.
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
			QuarterdeckURL:           "http://localhost:8888",
			QuarterdeckCSRFNamespace: "quarterdeck",
			Audience:                 authtest.Audience,
		},
		CSRF: config.CSRFConfig{
			Namespace: "endeavor",
		},
		Secure: secure.Config{
			ContentTypeNosniff:      false,
			CrossOriginOpenerPolicy: "noopener-allow-popups",
			ReferrerPolicy:          "same-origin",
			ContentSecurityPolicy: secure.CSPDirectives{
				DefaultSrc: []string{"http:"},
			},
		},
		Horizon: horizon.Config{
			RendererCacheSize:          4,
			ProviderCacheSize:          4,
			AttachmentMaxDownloadBytes: 1 << 20,
			AttachmentDownloadTimeout:  5 * time.Second,
			FinalizeTimeout:            5 * time.Second,
			ProviderRequestTimeout:     5 * time.Second,
			HTTPClientTimeout:          10 * time.Second,
		},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8080",
			Timeout: 10 * time.Second,
			Backoff: backoff.Config{
				Policy: backoff.PolicyLinear,
				Delay:  10 * time.Second,
				Factor: 2.0,
				Sigma:  750 * time.Millisecond,
			},
			MaxRetries: 3,
		},
		Daikon: config.MockDaikonConfig(),
		MCP: config.MCPConfig{
			RefreshControllerInterval:  time.Minute,
			IntegrationRefreshInterval: time.Second,
		},
		Catalog: config.CatalogConfig{
			SyncControllerInterval: 5 * time.Minute,
			ProviderSyncInterval:   time.Hour,
		},
		Blobs: blobs.Config{
			URI: "file:///tmp/blobs",
		},
		// Keep coffer enabled by default so test harnesses are aligned with the
		// production requirement that secret-bearing paths always have key config.
		Coffer: config.CofferConfig{
			Enabled: true,
			Keys: map[string]config.CofferKey{
				"": config.CofferKey(TestCofferDefaultPEM),
			},
		},
		Images: images.Config{
			Thumbnail: images.ThumbnailConfig{
				Width:               100,
				Height:              100,
				InterpolationFilter: enum.InterpolationFilterNearestNeighbor,
			},
		},
	}
}

// Config returns [Unmarked] after Mark() validation.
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

// InstallConfig calls [LoadEnv], builds config from [Unmarked], optionally sets databaseURL,
// then [config.Set] with cleanup.
func InstallConfig(t *testing.T, databaseURL string) {
	t.Helper()
	_ = prepareDatabaseConfig(t, databaseURL, TestConfigOptions{})
}

// PrepareTestConfig applies conftest defaults and points DatabaseURL at suite DSN.
func PrepareTestConfig(t *testing.T, s *tsuite.DatabaseSuite, opts TestConfigOptions) config.Config {
	t.Helper()
	dsnCopy := s.DSN()
	return prepareDatabaseConfig(t, (&dsnCopy).String(), opts)
}

// LoadEnv sets ENDEAVOR_STATIC_ROOT and applies [dotEnvKeysForTests] from the repository
// root .env when present. CI may set the same variables in the workflow environment.
func LoadEnv(t *testing.T) {
	t.Helper()
	os.Setenv("ENDEAVOR_STATIC_ROOT", StaticDir())
	os.Setenv("RADISH_DATABASE_URL", "mock:///")
	loadDotEnvKeys(t)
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
// [LoadEnv] does not load this key from .env.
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

// OpenRouterAPIKey returns ENDEAVOR_OPENROUTER_API_KEY when set ([LoadEnv] may load it from .env).
func OpenRouterAPIKey() (key string, ok bool) {
	return EnvVar("ENDEAVOR_OPENROUTER_API_KEY")
}

// RequireOpenRouterAPIKey returns [OpenRouterAPIKey]'s API key or fails the test immediately.
// Integration tests that need a live OpenRouter API key should skip under [testing.Short] and call this
// when not short, so missing configuration surfaces as a failure instead of a silent skip.
func RequireOpenRouterAPIKey(t *testing.T) string {
	t.Helper()
	return RequireEnvVar(t, "ENDEAVOR_OPENROUTER_API_KEY")
}

// OpenRouterEndpointURL returns ENDEAVOR_OPENROUTER_ENDPOINT_URL when set ([LoadEnv] may load it from .env).
func OpenRouterEndpointURL() (url string, ok bool) {
	return EnvVar("ENDEAVOR_OPENROUTER_ENDPOINT_URL")
}

// RequireOpenRouterEndpointURL returns [OpenRouterEndpointURL]'s endpoint URL or fails the test immediately.
// Integration tests that need a live OpenRouter endpoint URL should skip under [testing.Short] and call this
// when not short, so missing configuration surfaces as a failure instead of a silent skip.
func RequireOpenRouterEndpointURL(t *testing.T) string {
	t.Helper()
	return RequireEnvVar(t, "ENDEAVOR_OPENROUTER_ENDPOINT_URL")
}

// ---------------------------------------------------------------------------
// Public path helpers
// ---------------------------------------------------------------------------

// StaticDir returns the repository static file root for tests.
func StaticDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "../../web/static")
}

// ModuleRoot returns the absolute path to the repository root (directory with go.mod).
func ModuleRoot(t *testing.T) (rootDir string) {
	t.Helper()

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Logf("conftest: runtime.Caller(0) failed while resolving module root")
		t.Fatal("conftest: cannot resolve module root")
		return
	}

	rootDir = filepath.Join(filepath.Dir(filename), "..", "..", "..")

	var err error
	if rootDir, err = filepath.Abs(rootDir); err != nil {
		t.Logf("conftest: filepath.Abs(%q): %v", rootDir, err)
		t.Fatalf("conftest: cannot resolve module root")
		return
	}

	if _, err := os.Stat(filepath.Join(rootDir, "go.mod")); err != nil {
		t.Logf("conftest: no go.mod at %s (%v)", rootDir, err)
		t.Fatalf("conftest: cannot resolve module root")
		return
	}

	return rootDir
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// dotEnvKeysForTests is the allowlist of .env keys [LoadEnv] may set.
// ENDEAVOR_DATABASE_URL, ENDEAVOR_COFFER_*, ENDEAVOR_BLOBS_URI, task loader paths, etc.
// are omitted so tests do not point at the dev app database or mutate app coffer config.
var dotEnvKeysForTests = []string{
	"POSTGRES_DATABASE_URL",
	"ENDEAVOR_OPENROUTER_API_KEY",
	"ENDEAVOR_OPENROUTER_ENDPOINT_URL",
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
		if _, exists := os.LookupEnv(key); exists {
			continue // don't override loaded env vars
		}
		if v := strings.TrimSpace(m[key]); v != "" {
			if err := os.Setenv(key, v); err != nil {
				t.Logf("conftest: could not set %s from .env: %v", key, err)
				continue
			}
			loaded = append(loaded, key)
		}
	}
	if len(loaded) == 0 {
		t.Logf("conftest: .env at %s has none of %v (see .env.template)", envPath, dotEnvKeysForTests)
		return
	}
	t.Logf("conftest: loaded from %s: %s", envPath, strings.Join(loaded, ", "))
}

// prepareDatabaseConfig applies conftest defaults for tests that already have a DB URL.
func prepareDatabaseConfig(t *testing.T, databaseURL string, opts TestConfigOptions) config.Config {
	t.Helper()
	LoadEnv(t)
	c := Unmarked()
	if databaseURL != "" {
		c.DatabaseURL = databaseURL
	}
	if opts.Configure != nil {
		opts.Configure(&c)
	}
	marked, err := c.Mark()
	if err != nil {
		t.Fatalf("conftest: mark config: %v", err)
	}
	if err := config.Set(marked); err != nil {
		t.Fatalf("conftest: config.Set: %v", err)
	}
	t.Cleanup(config.Reset)
	return marked
}
