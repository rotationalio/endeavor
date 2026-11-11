package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/confire"
	"go.rtnl.ai/confire/contest"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/images"
	"go.rtnl.ai/gimlet/secure"

	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/backoff"
	"go.rtnl.ai/x/rlog"
)

// The values in the test environment variables should result a configuration that is
// equal to the validConfig variable when processed. Anytime a configuration value is
// added to this package, it should be added to this map and have a non-default value
// for testing and validation purposes.
var testEnv = contest.Env{
	"ENDEAVOR_MAINTENANCE":                                           "true",
	"ENDEAVOR_MODE":                                                  "debug",
	"ENDEAVOR_LOG_LEVEL":                                             "debug",
	"ENDEAVOR_CONSOLE_LOG":                                           "true",
	"ENDEAVOR_BIND_ADDR":                                             ":8000",
	"ENDEAVOR_ORIGIN":                                                "https://example.com",
	"ENDEAVOR_ALLOW_ORIGINS":                                         "https://example.com,https://auth.example.com,https://db.example.com",
	"ENDEAVOR_DOCS_NAME":                                             "Endeavor API Docs",
	"ENDEAVOR_COMPASS_URL":                                           "http://compass.example.com/",
	"ENDEAVOR_ORGANIZATION_ID":                                       "chaindrive",
	"ENDEAVOR_DATABASE_URL":                                          "postgres://foo:bar@localhost:5432/baz",
	"ENDEAVOR_READ_HEADER_TIMEOUT":                                   "1s",
	"ENDEAVOR_WRITE_TIMEOUT":                                         "2s",
	"ENDEAVOR_IDLE_TIMEOUT":                                          "3s",
	"ENDEAVOR_SHUTDOWN_TIMEOUT":                                      "4s",
	"ENDEAVOR_BLOBS_URI":                                             "file:///blobs",
	"ENDEAVOR_STATIC_SERVE":                                          "false",
	"ENDEAVOR_STATIC_ROOT":                                           "../web/static",
	"ENDEAVOR_STATIC_URL":                                            "https://example.com/static",
	"ENDEAVOR_AUTH_QUARTERDECK_URL":                                  "https://auth.example.com",
	"ENDEAVOR_AUTH_QUARTERDECK_CSRF_NAMESPACE":                       "quarterdeck.test",
	"ENDEAVOR_AUTH_AUDIENCE":                                         "https://example.com",
	"ENDEAVOR_CSRF_DISABLED":                                         "true",
	"ENDEAVOR_CSRF_NAMESPACE":                                        "endeavor.test",
	"ENDEAVOR_CSRF_SAFE_HTTP_METHODS":                                "GET,HEAD",
	"ENDEAVOR_CSRF_EXPECTED_ORIGINS":                                 "https://example.com,https://auth.example.com",
	"ENDEAVOR_CSRF_ALLOW_MISSING_METADATA":                           "true",
	"ENDEAVOR_CSRF_ALLOW_UNKNOWN_SITE":                               "true",
	"ENDEAVOR_CSRF_ALLOW_SITE_NONE":                                  "true",
	"ENDEAVOR_CSRF_ALLOWED_FETCH_MODES":                              "cors",
	"ENDEAVOR_CSRF_ALLOWED_FETCH_DESTINATIONS":                       "empty,document",
	"ENDEAVOR_CSRF_REQUIRE_FETCH_MODE":                               "true",
	"ENDEAVOR_CSRF_REQUIRE_FETCH_DESTINATION":                        "true",
	"ENDEAVOR_SECURE_CONTENT_TYPE_NOSNIFF":                           "false",
	"ENDEAVOR_SECURE_CROSS_ORIGIN_OPENER_POLICY":                     "noopener-allow-popups",
	"ENDEAVOR_SECURE_REFERRER_POLICY":                                "same-origin",
	"ENDEAVOR_SECURE_CONTENT_SECURITY_POLICY_DEFAULT_SRC":            "https:",
	"ENDEAVOR_SECURE_CONTENT_SECURITY_POLICY_REPORT_ONLY_SCRIPT_SRC": "'self',*.cloudflare.com",
	"ENDEAVOR_SECURE_CONTENT_SECURITY_POLICY_REPORT_ONLY_REPORT_TO":  "csp-endpoint",
	"ENDEAVOR_SECURE_REPORTING_ENDPOINTS":                            `csp-endpoint://example.com/csp-reports`,
	"ENDEAVOR_SECURE_HSTS_SECONDS":                                   "63244800",
	"ENDEAVOR_SECURE_HSTS_INCLUDE_SUBDOMAINS":                        "true",
	"ENDEAVOR_SECURE_HSTS_PRELOAD":                                   "true",
	"ENDEAVOR_MCP_CLIENT_REFRESH_CONTROLLER_INTERVAL":                "1m",
	"ENDEAVOR_MCP_CLIENT_INTEGRATION_REFRESH_INTERVAL":               "1s",
	"ENDEAVOR_MCP_SERVER_ENABLED":                                    "true",
	"ENDEAVOR_MCP_SERVER_ALLOW_WRITES":                               "true",
	"ENDEAVOR_MCP_SERVER_ALLOW_DESTRUCTIVE":                          "true",
	"ENDEAVOR_MCP_SERVER_INCLUDE":                                    "create_agent",
	"ENDEAVOR_MCP_SERVER_EXCLUDE":                                    "create_agent",
	"ENDEAVOR_CATALOG_SYNC_CONTROLLER_INTERVAL":                      "10m",
	"ENDEAVOR_CATALOG_PROVIDER_SYNC_INTERVAL":                        "30m",
	"ENDEAVOR_COMPASS_BASE":                                          "http://compass.example.com/",
	"ENDEAVOR_REFINE_URL":                                            "https://qa.example.com",
	"ENDEAVOR_REFINE_AUTH_URL":                                       "https://auth.qa.example.com/v1/authenticate",
	"ENDEAVOR_REFINE_CLIENT_ID":                                      "test-client-id",
	"ENDEAVOR_REFINE_CLIENT_SECRET":                                  "test-client-secret",
	"ENDEAVOR_REFINE_ACCESS_TOKEN":                                   "test-access-token",
	"ENDEAVOR_REFINE_REFRESH_TOKEN":                                  "test-refresh-token",
	"ENDEAVOR_REFINE_COMBINED_AGENT":                                 "compass3",
	"ENDEAVOR_REFINE_COMBINED_TASK":                                  "combined-refinement-3",
	"ENDEAVOR_REFINE_COMBINED_URL":                                   "https://qa.example.com/api/compass3/combined-refinement-3",
	"ENDEAVOR_REFINE_MODEL_PARAMS_AGENT":                             "compass3",
	"ENDEAVOR_REFINE_MODEL_PARAMS_TASK":                              "llm-parameter-tuning-3",
	"ENDEAVOR_REFINE_MODEL_PARAMS_URL":                               "https://qa.example.com/api/compass3/llm-parameter-tuning-3",
	"ENDEAVOR_REFINE_HISTORY_AGENT":                                  "compass3",
	"ENDEAVOR_REFINE_HISTORY_TASK":                                   "experiment-history-refinement-3",
	"ENDEAVOR_REFINE_HISTORY_URL":                                    "https://qa.example.com/api/compass3/experiment-history-refinement-3",
	"ENDEAVOR_REFINE_JUDGE_AGENT":                                    "compass3",
	"ENDEAVOR_REFINE_JUDGE_TASK":                                     "llm-as-a-judge-3",
	"ENDEAVOR_REFINE_JUDGE_URL":                                      "https://qa.example.com/api/compass3/llm-as-a-judge-3",
	"ENDEAVOR_COMPASS_TIMEOUT":                                       "150s",
	"ENDEAVOR_TASKS_ENABLE_LOADER":                                   "true",
	"ENDEAVOR_TASKS_LOADER_PATH":                                     "/dev/export/tasks/zipfile.zip",
	"ENDEAVOR_TASKS_BEACON_URL":                                      "https://beacon.example.com",
	"ENDEAVOR_TASKS_BEACON_TTL":                                      "5m",
	"ENDEAVOR_TASKS_BEACON_CREDENTIALS_TYPE":                         "basic",
	"ENDEAVOR_TASKS_BEACON_CREDENTIALS_USERNAME":                     "beacon",
	"ENDEAVOR_TASKS_BEACON_CREDENTIALS_PASSWORD":                     "secret",
	"RADISH_DATABASE_URL":                                            "postgres://radish:secret@localhost:5432/radish_tasks",
	"RADISH_NUM_WORKERS":                                             "4",
	"RADISH_TASK_RETRIES":                                            "5",
	"RADISH_TASK_TIMEOUT":                                            "128s",
	"RADISH_POLL_INTERVAL":                                           "7s",
	"RADISH_POLL_JITTER":                                             "250ms",
	"RADISH_RETENTION":                                               "36h",
	"RADISH_VACUUM_INTERVAL":                                         "2h",
	"RADISH_BACKOFF_POLICY":                                          "exponential",
	"RADISH_BACKOFF_DELAY":                                           "15s",
	"RADISH_BACKOFF_FACTOR":                                          "3.0",
	"RADISH_BACKOFF_JITTER":                                          "true",
	"RADISH_BACKOFF_SIGMA":                                           "1s",
	"ENDEAVOR_TELEMETRY_ENABLED":                                     "false",
	"OTEL_SERVICE_NAME":                                              "chaindrive",
	"GIMLET_OTEL_SERVICE_ADDR":                                       "example.com:8000",
	"ENDEAVOR_COFFER_ENABLED":                                        "true",
	"ENDEAVOR_COFFER_KEYS":                                           ":" + conftest.TestCofferDefaultPEM,
	"ENDEAVOR_IMAGES_THUMBNAIL_WIDTH":                                "100",
	"ENDEAVOR_IMAGES_THUMBNAIL_HEIGHT":                               "100",
	"ENDEAVOR_IMAGES_THUMBNAIL_INTERPOLATION_FILTER":                 "nearest_neighbor",
}

// This config should always pass validation and should match the testEnv.
// For a minimal valid config for tests, use [conftest.Config] or [conftest.Unmarked].
var validConfig = config.Config{
	Maintenance:       true,
	Mode:              gin.DebugMode,
	LogLevel:          rlog.LevelDecoder(rlog.LevelDebug),
	ConsoleLog:        true,
	BindAddr:          ":8000",
	Origin:            "https://example.com",
	AllowOrigins:      []string{"https://example.com", "https://auth.example.com", "https://db.example.com"},
	DocsName:          "Endeavor API Docs",
	OrganizationID:    "chaindrive",
	DatabaseURL:       "postgres://foo:bar@localhost:5432/baz",
	ReadHeaderTimeout: 1 * time.Second,
	WriteTimeout:      2 * time.Second,
	IdleTimeout:       3 * time.Second,
	ShutdownTimeout:   4 * time.Second,
	Blobs: blobs.Config{
		URI: "file:///blobs",
	},

	Static: config.StaticConfig{
		Serve: false,
		Root:  "../web/static",
		URL:   "https://example.com/static",
	},
	Auth: config.AuthConfig{
		QuarterdeckURL:           "https://auth.example.com",
		QuarterdeckCSRFNamespace: "quarterdeck.test",
		Audience:                 "https://example.com",
	},
	CSRF: config.CSRFConfig{
		Disabled:                 true,
		Namespace:                "endeavor.test",
		SafeHTTPMethods:          []string{"GET", "HEAD"},
		ExpectedOrigins:          []string{"https://example.com", "https://auth.example.com"},
		AllowMissingMetadata:     true,
		AllowUnknownSite:         true,
		AllowSiteNone:            true,
		AllowedFetchModes:        []string{"cors"},
		AllowedFetchDestinations: []string{"empty", "document"},
		RequireFetchMode:         true,
		RequireFetchDestination:  true,
	},
	Secure: secure.Config{
		ContentTypeNosniff:      false,
		CrossOriginOpenerPolicy: "noopener-allow-popups",
		ReferrerPolicy:          "same-origin",
		ContentSecurityPolicy: secure.CSPDirectives{
			DefaultSrc: []string{"https:"},
		},
		ContentSecurityPolicyReportOnly: secure.CSPDirectives{
			ScriptSrc: []string{"'self'", "*.cloudflare.com"},
			ReportTo:  "csp-endpoint",
		},
		ReportingEndpoints: map[string]string{"csp-endpoint": "//example.com/csp-reports"},
		HSTS: secure.HSTSConfig{
			Seconds:           63244800,
			IncludeSubdomains: true,
			Preload:           true,
		},
	},

	Compass: config.CompassConfig{
		Base:    "http://compass.example.com/",
		Timeout: 150 * time.Second,
		Backoff: backoff.Config{
			Policy: backoff.PolicyLinear,
			Delay:  10 * time.Second,
			Factor: 2.0,
			Sigma:  750 * time.Millisecond,
		},
		MaxRetries: 3,
	},
	Refine: config.RefineConfig{
		URL:              "https://qa.example.com",
		AuthURL:          "https://auth.qa.example.com/v1/authenticate",
		ClientID:         "test-client-id",
		ClientSecret:     "test-client-secret",
		AccessToken:      "test-access-token",
		RefreshToken:     "test-refresh-token",
		CombinedAgent:    "compass3",
		CombinedTask:     "combined-refinement-3",
		CombinedURL:      "https://qa.example.com/api/compass3/combined-refinement-3",
		ModelParamsAgent: "compass3",
		ModelParamsTask:  "llm-parameter-tuning-3",
		ModelParamsURL:   "https://qa.example.com/api/compass3/llm-parameter-tuning-3",
		HistoryAgent:     "compass3",
		HistoryTask:      "experiment-history-refinement-3",
		HistoryURL:       "https://qa.example.com/api/compass3/experiment-history-refinement-3",
		JudgeAgent:       "compass3",
		JudgeTask:        "llm-as-a-judge-3",
		JudgeURL:         "https://qa.example.com/api/compass3/llm-as-a-judge-3",
	},
	MCP: config.MCPConfig{
		Client: config.MCPClientConfig{
			RefreshControllerInterval:  1 * time.Minute,
			IntegrationRefreshInterval: 1 * time.Second,
		},
		Server: config.MCPServerConfig{
			Enabled:          true,
			AllowWrites:      true,
			AllowDestructive: true,
			Include:          []string{"create_agent"},
			Exclude:          []string{"create_agent"},
		},
	},
	Catalog: config.CatalogConfig{
		SyncControllerInterval: 10 * time.Minute,
		ProviderSyncInterval:   30 * time.Minute,
	},
	Tasks: config.TasksConfig{
		EnableLoader: true,
		LoaderPath:   "/dev/export/tasks/zipfile.zip",
		Beacon: config.BeaconConfig{
			URL: "https://beacon.example.com",
			TTL: 5 * time.Minute,
			Credentials: credentials.Config{
				Type:     "basic",
				Username: "beacon",
				Password: "secret",
			},
		},
	},
	Daikon: config.DaikonConfig{Config: radish.Config{
		DatabaseURL:    "postgres://radish:secret@localhost:5432/radish_tasks",
		NumWorkers:     4,
		TaskRetries:    5,
		TaskTimeout:    128 * time.Second,
		CleanupTimeout: 5 * time.Second,
		PollInterval:   7 * time.Second,
		PollJitter:     250 * time.Millisecond,
		Retention:      36 * time.Hour,
		VacuumInterval: 2 * time.Hour,
		Backoff: backoff.Config{
			Policy: "exponential",
			Delay:  15 * time.Second,
			Factor: 3.0,
			Jitter: true,
			Sigma:  1 * time.Second,
		},
	}},
	Telemetry: config.TelemetryConfig{
		Enabled:     false,
		ServiceName: "chaindrive",
		ServiceAddr: "example.com:8000",
	},
	Coffer: config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEM),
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

// Test that a configuration error contains exactly one error with the expected field
// for independent validation testing.
func assertFieldError(t *testing.T, field string, err error) {
	switch {
	case confire.IsValidationErrors(err):
		errs, _ := confire.ValidationErrors(err)
		require.Len(t, errs, 1, "expected exactly one configuration error but got %s", errs)
		require.Equal(t, field, errs[0].Field(), "expected error field to be %s but got %s", field, errs[0].Field())
	case confire.IsInvalidConfig(err):
		errs, _ := confire.InvalidConfig(err)
		require.Equal(t, field, errs.Field(), "expected error field to be %s but got %s", field, errs.Field())
	default:
		require.Fail(t, "expected error to be of type *ConfigurationErrors or *InvalidConfiguration but got: %T", err)
	}
}

// isolateConfigEnv clears config-related environment variables for one test scope,
// then restores the prior process environment in cleanup.
func isolateConfigEnv(t *testing.T) {
	t.Helper()

	keys := make([]string, 0, 32)
	original := make(map[string]string, 32)

	for _, env := range os.Environ() {
		key, _, ok := strings.Cut(env, "=")
		if !ok {
			continue
		}

		if strings.HasPrefix(key, "ENDEAVOR_") || strings.HasPrefix(key, "RADISH_") || strings.HasPrefix(key, "OTEL_") || strings.HasPrefix(key, "GIMLET_OTEL_") {
			keys = append(keys, key)
			original[key] = os.Getenv(key)
			_ = os.Unsetenv(key)
		}
	}

	t.Cleanup(func() {
		for _, key := range keys {
			_ = os.Setenv(key, original[key])
		}
	})
}

func TestConfig(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		isolateConfigEnv(t)
		t.Cleanup(testEnv.Set())

		validConfig, err := validConfig.Mark()
		require.NoError(t, err, "should be able to mark valid config (update config_test.go)")

		conf, err := config.New()
		require.NoError(t, err, "could not process config from environment")
		require.Equal(t, validConfig, *conf, "valid config should be equal to the expected valid config")
	})

	t.Run("Invalid", func(t *testing.T) {
		isolateConfigEnv(t)
		t.Cleanup(testEnv.Set())

		// Set the invalid environment variables one at a time and reset once the test is complete.
		invalid := contest.Env{
			"ENDEAVOR_MODE": "invalid",
		}

		// The expected errors for each invalid environment variable.
		errs := map[string]string{
			"ENDEAVOR_MODE": "invalid configuration: mode must be one of: release, debug, test",
		}

		for key := range invalid {
			cleanup := invalid.Set(key)
			_, err := config.New()
			require.EqualError(t, err, errs[key], "expected error for %s environment variable", key)
			cleanup()
		}
	})
}

func TestDefaultConfig(t *testing.T) {
	// Remove any environment variables that may be set
	t.Cleanup(testEnv.Clear())

	// Required environment variables should be set
	os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join(os.Getenv("GOPATH"), "src", "go.rtnl.ai", "endeavor", "pkg", "web", "static"))
	os.Setenv("ENDEAVOR_COFFER_KEYS", ":"+conftest.TestCofferDefaultPEM)
	os.Setenv("RADISH_DATABASE_URL", "mock:///")
	os.Setenv("RADISH_TASK_TIMEOUT", "128s")

	conf, err := config.New()
	require.NoError(t, err, "could not process config from environment")
	require.False(t, conf.IsZero(), "processed config should not be zero valued")
}

func TestEnsureMinTimeout(t *testing.T) {
	for _, tc := range []struct {
		name        string
		taskTimeout time.Duration
		timeouts    []time.Duration
		wantError   string
	}{
		{
			name:        "no timeouts",
			taskTimeout: 0,
		},
		{
			name:        "configured timeout without minimum",
			taskTimeout: 1 * time.Minute,
		},
		{
			name:        "non-positive minimums are ignored",
			taskTimeout: 1 * time.Minute,
			timeouts:    []time.Duration{-1 * time.Minute, 0},
		},
		{
			name:        "below minimum",
			taskTimeout: 1 * time.Minute,
			timeouts:    []time.Duration{2 * time.Minute},
			wantError:   "task timeout 1m0s is too short; minimum is 2m0s",
		},
		{
			name:        "negative timeout below minimum",
			taskTimeout: -1 * time.Second,
			timeouts:    []time.Duration{1 * time.Second},
			wantError:   "task timeout -1s is too short; minimum is 1s",
		},
		{
			name:        "equal to minimum",
			taskTimeout: 2 * time.Minute,
			timeouts:    []time.Duration{2 * time.Minute},
		},
		{
			name:        "above minimum",
			taskTimeout: 3 * time.Minute,
			timeouts:    []time.Duration{2 * time.Minute},
		},
		{
			name:        "uses largest minimum",
			taskTimeout: 2 * time.Minute,
			timeouts:    []time.Duration{1 * time.Minute, 3 * time.Minute, 2 * time.Minute},
			wantError:   "task timeout 2m0s is too short; minimum is 3m0s",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := config.EnsureMinRadishTimeout(tc.taskTimeout, tc.timeouts...)
			if tc.wantError == "" {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, tc.wantError)
			}
		})
	}
}

func TestDaikonConfigValidate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		require.NoError(t, config.MockDaikonConfig().Validate())
	})

	t.Run("task timeout too short", func(t *testing.T) {
		conf := config.MockDaikonConfig()
		conf.TaskTimeout = 127 * time.Second

		err := conf.Validate()
		require.ErrorContains(t, err, "task timeout 2m7s is too short; minimum is 2m8s")
	})
}

func TestIsZero(t *testing.T) {
	t.Run("Unprocessed", func(t *testing.T) {
		conf := conftest.Unmarked()
		require.True(t, conf.IsZero(), "unprocessed config should be zero valued")
	})

	t.Run("Marked", func(t *testing.T) {
		conf := conftest.Unmarked()
		marked, err := conf.Mark()
		require.NoError(t, err, "should be able to mark valid config")
		require.False(t, marked.IsZero(), "marked config should not be zero valued")
	})

	t.Run("Processed", func(t *testing.T) {
		t.Cleanup(testEnv.Set())

		conf, err := config.New()
		require.NoError(t, err, "could not process config from environment")
		require.False(t, conf.IsZero(), "processed config should not be zero valued")
	})

	t.Run("Empty", func(t *testing.T) {
		conf := config.Config{}
		require.True(t, conf.IsZero(), "new config should be zero valued")
	})
}

func TestMark(t *testing.T) {
	// Ensure that only valid configs are markable without error and any errors return
	// a config that is zero-valued.
	t.Run("Valid", func(t *testing.T) {
		marked, err := conftest.Unmarked().Mark()
		require.NoError(t, err, "should be able to mark valid config")
		require.False(t, marked.IsZero(), "marked config should not be zero valued")
	})

	t.Run("Invalid", func(t *testing.T) {
		// Ensure we return a zero config for all validation paths
		testCases := []config.Config{
			{
				Mode: "invalidmode",
			},
			{
				Mode:         validConfig.Mode,
				BindAddr:     validConfig.BindAddr,
				Origin:       validConfig.Origin,
				AllowOrigins: validConfig.AllowOrigins,
				DatabaseURL:  validConfig.DatabaseURL,
			},
			{
				Mode:         validConfig.Mode,
				BindAddr:     validConfig.BindAddr,
				Origin:       validConfig.Origin,
				AllowOrigins: validConfig.AllowOrigins,
				DatabaseURL:  validConfig.DatabaseURL,
				Static:       validConfig.Static,
			},
			{
				Mode:         validConfig.Mode,
				BindAddr:     validConfig.BindAddr,
				Origin:       validConfig.Origin,
				AllowOrigins: validConfig.AllowOrigins,
				DatabaseURL:  validConfig.DatabaseURL,
				Static:       validConfig.Static,
				Auth:         validConfig.Auth,
			},
			{
				Mode:        validConfig.Mode,
				BindAddr:    validConfig.BindAddr,
				Origin:      validConfig.Origin,
				DatabaseURL: validConfig.DatabaseURL,
				Static:      validConfig.Static,
				Auth:        validConfig.Auth,
				CSRF:        validConfig.CSRF,
			},
		}
		for i, conf := range testCases {
			marked, err := conf.Mark()
			require.Error(t, err, "should not be able to mark invalid config on test case %d", i)
			require.True(t, marked.IsZero(), "config returned from failed mark should be zero valued on test case %d", i)
		}
	})
}

// TestSetDoesNotPoisonGet ensures that a failed call to config.Set (due to invalid config)
// does not overwrite the previously stored valid config or poison subsequent calls to config.Get.
// The test first sets a valid config, confirms retrieval via Get, then tries to set an invalid config
// (which should be rejected), and confirms that the stored config remains the last valid one.
func TestSetDoesNotPoisonGet(t *testing.T) {
	t.Cleanup(config.Reset)

	good := conftest.Config()
	require.NoError(t, config.Set(good))

	got, gerr := config.Get()
	require.NoError(t, gerr)
	require.Equal(t, good.Mode, got.Mode)
	require.Equal(t, good.Origin, got.Origin)

	bad := good
	bad.Mode = "not-a-valid-mode"
	require.Error(t, config.Set(bad), "Set should return Mark/validation error")

	got, gerr = config.Get()
	require.NoError(t, gerr, "Get must not surface a failed Set's validation error")
	require.Equal(t, good.Mode, got.Mode, "stored global config must be unchanged after failed Set")
}

func TestValidate(t *testing.T) {
	// Override the global validConfig with a local testing config.
	validConfig := conftest.Config()

	// Create a set of test cases of populated configs (without nested configs) that
	// have one field that is not valid, and test valid vs. invalid at the config level
	t.Run("Valid", func(t *testing.T) {
		require.NoError(t, validConfig.Validate(), "valid config should pass validation")
	})

	t.Run("Mode", func(t *testing.T) {
		invalid := validConfig
		invalid.Mode = "invalidmode"
		err := invalid.Validate()
		assertFieldError(t, "mode", err)
	})

	t.Run("BindAddr", func(t *testing.T) {
		invalid := validConfig
		invalid.BindAddr = ""
		err := invalid.Validate()
		assertFieldError(t, "bindAddr", err)

		invalid = validConfig
		invalid.BindAddr = "invalidhost"
		err = invalid.Validate()
		assertFieldError(t, "bindAddr", err)
	})

	t.Run("Origin", func(t *testing.T) {
		invalid := validConfig
		invalid.Origin = ""
		err := invalid.Validate()
		assertFieldError(t, "origin", err)

		invalid = validConfig
		invalid.Origin = "not-a-uri"
		err = invalid.Validate()
		assertFieldError(t, "origin", err)
	})
}

func TestBeaconConfigValidateAllowsMissingCredentials(t *testing.T) {
	c := config.BeaconConfig{
		URL:         "https://beacon.example.com",
		TTL:         5 * time.Minute,
		Credentials: credentials.Config{},
	}
	require.NoError(t, c.Validate(), "missing credentials should not fail validation on their own")
	require.False(t, c.RefreshEnabled(), "refresh should be disabled until URL, TTL, and credentials are all present")
}

func TestCookieDomain(t *testing.T) {
	// Test origins for http://example.com, https://example.com, https://auth.example.com
	// http://localhost:8000, etc.
	t.Run("ParseDomain", func(t *testing.T) {
		tests := []struct {
			origin string
			domain string
		}{
			{
				origin: "http://example.com",
				domain: "example.com",
			},
			{
				origin: "https://example.com",
				domain: "example.com",
			},
			{
				origin: "https://auth.example.com",
				domain: "auth.example.com",
			},
			{
				origin: "http://localhost:8000",
				domain: "localhost",
			},
			{
				origin: "http://localhost:8888",
				domain: "localhost",
			},
			{
				origin: "http://localhost:4444",
				domain: "localhost",
			},
		}

		for i, test := range tests {
			conf := validConfig
			conf.Origin = test.origin
			domain := conf.CookieDomain()
			require.Equal(t, test.domain, domain, "parsed cookie domain should match expected on test case %d", i)
		}
	})
}

func TestCookieDomains(t *testing.T) {
	// Test https://example.com, https://auth.example.com, https://db.example.com
	// Test http://localhost:8000, http://localhost:8888, http://localhost:4444
	t.Run("ParseDomains", func(t *testing.T) {
		tests := []struct {
			origins []string
			domains []string
		}{
			{
				origins: []string{"https://example.com", "https://auth.example.com", "https://db.example.com"},
				domains: []string{"example.com", "auth.example.com", "db.example.com"},
			},
			{
				origins: []string{"http://localhost:8000", "http://localhost:8888", "http://localhost:4444"},
				domains: []string{"localhost"},
			},
			{
				origins: []string{"https://example.com", "https://auth.example.com", "https://db.example.com", "http://localhost:8000", "http://localhost:8888", "http://localhost:4444"},
				domains: []string{"example.com", "auth.example.com", "db.example.com", "localhost"},
			},
		}

		for i, test := range tests {
			conf := validConfig
			conf.AllowOrigins = test.origins
			domains := conf.CookieDomains()
			require.ElementsMatch(t, test.domains, domains, "parsed cookie domains should match expected on test case %d", i)
		}
	})
}
