package config_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/x/radish"
)

var testEnv = map[string]string{
	"ENDEAVOR_MAINTENANCE":                                "true",
	"ENDEAVOR_MODE":                                       "debug",
	"ENDEAVOR_LOG_LEVEL":                                  "debug",
	"ENDEAVOR_CONSOLE_LOG":                                "true",
	"ENDEAVOR_DATABASE_URL":                               "bolt:///tmp/documents.db",
	"ENDEAVOR_BIND_ADDR":                                  ":8000",
	"ENDEAVOR_ORIGIN":                                     "https://example.com",
	"ENDEAVOR_ALLOW_ORIGINS":                              "https://example.com,https://auth.example.com,https://db.example.com",
	"ENDEAVOR_DOCS_NAME":                                  "Endeavor API Docs",
	"ENDEAVOR_COMPASS_URL":                                "http://compass.example.com/",
	"ENDEAVOR_STATIC_SERVE":                               "false",
	"ENDEAVOR_STATIC_ROOT":                                "../web/static",
	"ENDEAVOR_STATIC_URL":                                 "https://example.com/static",
	"ENDEAVOR_AUTH_QUARTERDECK_URL":                       "https://auth.example.com",
	"ENDEAVOR_AUTH_AUDIENCE":                              "https://example.com",
	"ENDEAVOR_CSRF_COOKIE_TTL":                            "15m",
	"ENDEAVOR_CSRF_SECRET":                                "123abc",
	"ENDEAVOR_SECURE_CONTENT_TYPE_NOSNIFF":                "false",
	"ENDEAVOR_SECURE_CROSS_ORIGIN_OPENER_POLICY":          "noopener-allow-popups",
	"ENDEAVOR_SECURE_REFERRER_POLICY":                     "same-origin",
	"ENDEAVOR_SECURE_CONTENT_SECURITY_POLICY_DEFAULT_SRC": "https:",
	"ENDEAVOR_SECURE_CONTENT_SECURITY_POLICY_REPORT_ONLY_SCRIPT_SRC": "'self',*.cloudflare.com",
	"ENDEAVOR_SECURE_CONTENT_SECURITY_POLICY_REPORT_ONLY_REPORT_TO":  "csp-endpoint",
	"ENDEAVOR_SECURE_REPORTING_ENDPOINTS":                            `csp-endpoint://example.com/csp-reports`,
	"ENDEAVOR_SECURE_HSTS_SECONDS":                                   "63244800",
	"ENDEAVOR_SECURE_HSTS_INCLUDE_SUBDOMAINS":                        "true",
	"ENDEAVOR_SECURE_HSTS_PRELOAD":                                   "true",
	"ENDEAVOR_INFERENCE_ENDPOINT_URL":                                "http://openai.example.com",
	"ENDEAVOR_INFERENCE_API_KEY":                                     "apikey",
	"ENDEAVOR_HORIZON_RENDERER_CACHE_SIZE":                           "4",
	"ENDEAVOR_RADISH_WORKERS":                                        "8",
	"ENDEAVOR_RADISH_QUEUE_SIZE":                                     "100",
	"ENDEAVOR_MCP_REFRESH_CONTROLLER_INTERVAL":                       "1m",
	"ENDEAVOR_MCP_INTEGRATION_REFRESH_INTERVAL":                      "1s",
	"ENDEAVOR_TELEMETRY_ENABLED":                                     "false",
	"OTEL_SERVICE_NAME":                                              "chaindrive",
	"GIMLET_OTEL_SERVICE_ADDR":                                       "example.com:8000",
	"ENDEAVOR_BLOBS_URI":                                             "file:///blobs",
	"ENDEAVOR_COMPASS_BASE":                                          "http://compass.example.com/",
	"ENDEAVOR_COMPASS_TIMEOUT":                                       "150s",
}

// This config should always pass validation
var validConfig = config.Config{
	Mode:         gin.TestMode,
	BindAddr:     ":8080",
	Origin:       "http://localhost:8080",
	AllowOrigins: []string{"http://localhost:8080"},
	DatabaseURL:  "mock:///",
	Static: config.StaticConfig{
		Serve: false,
		Root:  "../web/static",
		URL:   "https://example.com/static",
	},
	Auth: config.AuthConfig{
		QuarterdeckURL: "http://localhost:8888",
		Audience:       authtest.Audience,
	},
	CSRF: config.CSRFConfig{
		CookieTTL: 15 * time.Minute,
		Secret:    "",
	},
	Inference: config.InferenceConfig{
		EndpointURL: "mock://",
		APIKey:      "apikey",
	},
	Horizon: config.HorizonConfig{
		RendererCacheSize: 4,
	},
	Radish: config.RadishConfig{
		Workers:   1,
		QueueSize: 0,
	},
	MCP: config.MCPConfig{
		RefreshControllerInterval:  1 * time.Minute,
		IntegrationRefreshInterval: 1 * time.Second,
	},
	Blobs: blobs.Config{
		URI: "file:///blobs",
	},
	Compass: config.CompassConfig{
		Base:    "http://compass.example.com/",
		Timeout: 150 * time.Second,
	},
}

// Test that a configuration error contains exactly one error with the expected field
// for independent validation testing.
func assertFieldError(t *testing.T, field string, err error) {
	ce, ok := err.(errors.ConfigurationErrors)
	require.True(t, ok, "expected error to be of type *ConfigurationErrors but got: %T", err)
	errs := ce.Errors()
	require.Len(t, errs, 1, "expected exactly one configuration error but got %s", errs)
	require.Equal(t, field, errs[0].Field(), "expected error field to be %s but got %s", field, errs[0].Field())
}

func TestConfig(t *testing.T) {
	// Set required environment variables
	t.Cleanup(cleanupEnv())
	setEnv()

	conf, err := config.New()
	require.NoError(t, err, "could not process config from environment")
	require.True(t, conf.Maintenance)
	require.Equal(t, testEnv["ENDEAVOR_MODE"], conf.Mode)
	require.Equal(t, strings.ToUpper(testEnv["ENDEAVOR_LOG_LEVEL"]), conf.LogLevel.String())
	require.Equal(t, true, conf.ConsoleLog)
	require.Equal(t, testEnv["ENDEAVOR_DATABASE_URL"], conf.DatabaseURL)
	require.Equal(t, testEnv["ENDEAVOR_BIND_ADDR"], conf.BindAddr)
	require.Equal(t, testEnv["ENDEAVOR_ORIGIN"], conf.Origin)
	require.Equal(t, []string{"https://example.com", "https://auth.example.com", "https://db.example.com"}, conf.AllowOrigins)
	require.Equal(t, testEnv["ENDEAVOR_DOCS_NAME"], conf.DocsName)
	require.Equal(t, testEnv["ENDEAVOR_COMPASS_URL"], conf.CompassURL)
	require.False(t, conf.Static.Serve)
	require.Equal(t, testEnv["ENDEAVOR_STATIC_ROOT"], conf.Static.Root)
	require.Equal(t, testEnv["ENDEAVOR_STATIC_URL"], conf.Static.URL)
	require.Equal(t, testEnv["ENDEAVOR_AUTH_QUARTERDECK_URL"], conf.Auth.QuarterdeckURL)
	require.Equal(t, testEnv["ENDEAVOR_AUTH_AUDIENCE"], conf.Auth.Audience)
	require.Equal(t, 15*time.Minute, conf.CSRF.CookieTTL)
	require.Equal(t, testEnv["ENDEAVOR_CSRF_SECRET"], conf.CSRF.Secret)
	require.False(t, conf.Secure.ContentTypeNosniff)
	require.Equal(t, testEnv["ENDEAVOR_SECURE_CROSS_ORIGIN_OPENER_POLICY"], conf.Secure.CrossOriginOpenerPolicy)
	require.Equal(t, testEnv["ENDEAVOR_SECURE_REFERRER_POLICY"], conf.Secure.ReferrerPolicy)
	require.Equal(t, "default-src https:", conf.Secure.ContentSecurityPolicy.Directive())
	require.Equal(t, "script-src 'self' *.cloudflare.com; report-to csp-endpoint", conf.Secure.ContentSecurityPolicyReportOnly.Directive())
	require.Equal(t, map[string]string{"csp-endpoint": "//example.com/csp-reports"}, conf.Secure.ReportingEndpoints)
	require.Equal(t, 63244800, conf.Secure.HSTS.Seconds)
	require.True(t, conf.Secure.HSTS.IncludeSubdomains)
	require.True(t, conf.Secure.HSTS.Preload)
	require.Equal(t, testEnv["ENDEAVOR_INFERENCE_ENDPOINT_URL"], conf.Inference.EndpointURL)
	require.Equal(t, testEnv["ENDEAVOR_INFERENCE_API_KEY"], conf.Inference.APIKey)
	require.Equal(t, 8, conf.Radish.Workers)
	require.Equal(t, 100, conf.Radish.QueueSize)
	require.Equal(t, 1*time.Minute, conf.MCP.RefreshControllerInterval)
	require.Equal(t, 1*time.Second, conf.MCP.IntegrationRefreshInterval)
	require.False(t, conf.Telemetry.Enabled)
	require.Equal(t, testEnv["OTEL_SERVICE_NAME"], conf.Telemetry.ServiceName)
	require.Equal(t, testEnv["GIMLET_OTEL_SERVICE_ADDR"], conf.Telemetry.ServiceAddr)
	require.Equal(t, testEnv["ENDEAVOR_BLOBS_URI"], conf.Blobs.URI)
	require.Equal(t, testEnv["ENDEAVOR_COMPASS_BASE"], conf.Compass.Base)
	require.Equal(t, 150*time.Second, conf.Compass.Timeout)
	// A processed config should not be zero valued
	require.False(t, conf.IsZero(), "processed config should not be zero valued")
}

func TestDefaultConfig(t *testing.T) {
	// Remove any environment variables that may be set
	t.Cleanup(cleanupEnv())
	clearEnv()

	// Required environment variables should be set
	os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join(os.Getenv("GOPATH"), "src", "go.rtnl.ai", "endeavor", "pkg", "web", "static"))

	conf, err := config.New()
	require.NoError(t, err, "could not process config from environment")
	require.False(t, conf.IsZero(), "processed config should not be zero valued")
}

func TestIsZero(t *testing.T) {

	t.Run("Unprocessed", func(t *testing.T) {
		conf := config.Config{
			Maintenance:  true,
			Mode:         gin.TestMode,
			BindAddr:     ":8080",
			Origin:       "http://localhost:8080",
			AllowOrigins: []string{"http://localhost:8080"},
			DatabaseURL:  "mock:///",
			Static: config.StaticConfig{
				Serve: false,
				Root:  "../web/static",
				URL:   "https://example.com/static",
			},
		}
		require.True(t, conf.IsZero(), "unprocessed config should be zero valued")
	})

	t.Run("Marked", func(t *testing.T) {
		marked, err := validConfig.Mark()
		require.NoError(t, err, "should be able to mark valid config")
		require.False(t, marked.IsZero(), "marked config should not be zero valued")
	})

	t.Run("Processed", func(t *testing.T) {
		t.Cleanup(cleanupEnv())
		setEnv()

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
		marked, err := validConfig.Mark()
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
			{
				Mode:        validConfig.Mode,
				BindAddr:    validConfig.BindAddr,
				Origin:      validConfig.Origin,
				DatabaseURL: validConfig.DatabaseURL,
				Static:      validConfig.Static,
				Auth:        validConfig.Auth,
				CSRF:        validConfig.CSRF,
				Inference:   validConfig.Inference,
			},
		}
		for i, conf := range testCases {
			marked, err := conf.Mark()
			require.Error(t, err, "should not be able to mark invalid config on test case %d", i)
			require.True(t, marked.IsZero(), "config returned from failed mark should be zero valued on test case %d", i)
		}
	})
}

func TestValidate(t *testing.T) {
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
		invalid.Origin = "notauri"
		err = invalid.Validate()
		assertFieldError(t, "origin", err)
	})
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

func TestStaticConfigValidate(t *testing.T) {

	t.Run("Valid", func(t *testing.T) {
		require.NoError(t, validConfig.Static.Validate(), "valid static config should pass validation")
	})

	t.Run("Invalid", func(t *testing.T) {
		tests := []struct {
			name string
			conf config.StaticConfig
			err  string
		}{
			{
				"root is required",
				config.StaticConfig{
					Serve: true,
					URL:   "/static",
				},
				"invalid configuration: staticRoot is required but not set",
			},
			{
				"root does not exist",
				config.StaticConfig{
					Serve: true,
					Root:  "/var/lib/www/not-a-directory",
					URL:   "/static",
				},
				"invalid configuration: staticRoot directory does not exist",
			},
			{
				"url is required",
				config.StaticConfig{
					Serve: true,
					Root:  "../web/static",
				},
				"invalid configuration: staticURL is required but not set",
			},
			{
				"url is not a valid URL",
				config.StaticConfig{
					Serve: false,
					Root:  "../web/static",
					URL:   "://not-a-url",
				},
				"invalid configuration: staticURL must be a valid URL or an absolute path starting with a slash",
			},
			{
				"url is not an absolute path starting with a slash",
				config.StaticConfig{
					Serve: true,
					Root:  "../web/static",
					URL:   "not-a-slash",
				},
				"invalid configuration: staticURL must be a valid URL or an absolute path starting with a slash",
			},
			{
				"url is a remote URL and serve is true",
				config.StaticConfig{
					Serve: true,
					Root:  "../web/static",
					URL:   "https://example.com/static",
				},
				"invalid configuration: staticURL cannot use a remote URL if static files are served from the filesystem",
			},
			{
				"url is a absolute URL and serve is false",
				config.StaticConfig{
					Serve: false,
					Root:  "../web/static",
					URL:   "/static",
				},
				"invalid configuration: staticURL must be a remote url if static files are not served from the filesystem",
			},
		}

		for _, test := range tests {
			err := test.conf.Validate()
			require.EqualError(t, err, test.err, "expected static config validation error on test case %q", test.name)
		}
	})
}

func TestAuthConfigValidate(t *testing.T) {
	// Create a valid test case and test it.
	t.Run("Valid", func(t *testing.T) {
		conf := validConfig.Auth
		require.NoError(t, conf.Validate(), "valid auth config should pass validation")
	})

	// Create a list of auth configs where only one field is invalid and test the error case is correct.
	t.Run("QuarterdeckURL", func(t *testing.T) {
		invalid := validConfig.Auth
		invalid.QuarterdeckURL = ""
		err := invalid.Validate()
		assertFieldError(t, "quarterdeckURL", err)

		invalid = validConfig.Auth
		invalid.QuarterdeckURL = "notauri"
		err = invalid.Validate()
		assertFieldError(t, "quarterdeckURL", err)
	})

	t.Run("Audience", func(t *testing.T) {
		invalid := validConfig.Auth
		invalid.Audience = ""
		err := invalid.Validate()
		assertFieldError(t, "audience", err)

		invalid = validConfig.Auth
		invalid.Audience = "notauri"
		err = invalid.Validate()
		assertFieldError(t, "audience", err)
	})
}

func TestAuthURLs(t *testing.T) {
	conf := validConfig.Auth
	require.NoError(t, conf.Validate(), "valid auth config should pass validation")

	t.Run("Config", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
		require.Equal(t, "http://localhost:8888/.well-known/openid-configuration", conf.ConfigURL(), "AuthConfig.ConfigURL() should return the expected URL")
	})

	t.Run("LoginURL", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
		require.Equal(t, "http://localhost:8888/v1/login", conf.PrepareLoginURL().String(), "AuthConfig.PrepareLoginURL() should return the expected URL")
	})

	t.Run("LogoutURL", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
		require.Equal(t, "http://localhost:8888/logout", conf.LogoutURL(), "AuthConfig.LogoutURL() should return the expected URL")
	})
}

func TestCSRFConfigValidate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		tests := []config.CSRFConfig{
			{
				CookieTTL: 20 * time.Minute,
				Secret:    "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
			},
			{
				CookieTTL: 30 * time.Minute,
				Secret:    "",
			},
		}

		for i, conf := range tests {
			require.NoError(t, conf.Validate(), "expected csrf config validation to pass on test case %d", i)
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		tests := []struct {
			conf config.CSRFConfig
			errs string
		}{
			{
				conf: config.CSRFConfig{
					CookieTTL: 0,
					Secret:    "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
				},
				errs: "invalid configuration: csrf.cookieTTL is required but not set",
			},
			{
				conf: config.CSRFConfig{
					CookieTTL: 20 * time.Minute,
					Secret:    "invalidhexstring",
				},
				errs: "invalid configuration: csrf.secret could not parse secret: encoding/hex: invalid byte: U+0069 'i'",
			},
		}

		for i, test := range tests {
			err := test.conf.Validate()
			require.EqualError(t, err, test.errs, "expected csrf config validation error on test case %d", i)
		}
	})
}

func TestCSRFGetSecret(t *testing.T) {
	t.Run("WithSecret", func(t *testing.T) {
		conf := config.CSRFConfig{
			CookieTTL: 20 * time.Minute,
			Secret:    "000102030405060708090a0b0c0d0e0f",
		}
		require.NoError(t, conf.Validate(), "should be able to validate the csrf config with a secret")
		require.Equal(t, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, conf.GetSecret())
	})

	t.Run("WithoutSecret", func(t *testing.T) {
		conf := config.CSRFConfig{
			CookieTTL: 20 * time.Minute,
			Secret:    "",
		}
		require.NoError(t, conf.Validate(), "should be able to validate the csrf config without a secret")

		// Require secret is 65 characters that aren't all zeros
		secret := conf.GetSecret()
		require.Len(t, secret, 65)
		require.NotEqual(t, bytes.Repeat([]byte{0}, 65), secret)

		// Require generating a new secret doesn't return the original
		require.NotEqual(t, secret, conf.GetSecret())
	})
}

func TestInferenceConfigValidate(t *testing.T) {
	// Create a valid test case and test it.
	t.Run("Valid", func(t *testing.T) {
		conf := validConfig.Inference
		require.NoError(t, conf.Validate(), "valid inference config should pass validation")
	})

	// Create a list of Inference configs where only one field is invalid and test the error case is correct.
	t.Run("EndpointURL", func(t *testing.T) {
		invalid := validConfig.Inference
		invalid.EndpointURL = ""
		err := invalid.Validate()
		assertFieldError(t, "endpointURL", err)
	})
}

func TestRadishConfigValidate(t *testing.T) {
	// Create a valid test case and test it.
	t.Run("Valid", func(t *testing.T) {
		conf := validConfig.Radish
		require.NoError(t, conf.Validate(), "valid radish config should pass validation")
	})

	// Create a list of Radish configs where only one field is invalid and test the error case is correct.
	t.Run("Workers", func(t *testing.T) {
		invalid := validConfig.Radish
		invalid.Workers = 0
		err := invalid.Validate()
		assertFieldError(t, "workers", err)

		invalid = validConfig.Radish
		invalid.Workers = -1
		err = invalid.Validate()
		assertFieldError(t, "workers", err)
	})

	t.Run("QueueSize", func(t *testing.T) {
		invalid := validConfig.Radish
		invalid.QueueSize = -1
		err := invalid.Validate()
		assertFieldError(t, "queueSize", err)
	})
}

func TestRadishOptions(t *testing.T) {
	// Test creating a Radish manager from the config options
	t.Run("Options", func(t *testing.T) {
		conf := validConfig.Radish
		opts := conf.Options()
		require.Len(t, opts, 2, "expected two options to be returned from RadishConfig.Options()")

		manager, err := radish.New(opts...)
		require.NoError(t, err, "should be able to create a Radish manager from the config options")
		require.NotNil(t, manager, "expected a non-nil Radish manager from the config options")
	})
}

// Returns the current environment for the specified keys, or if no keys are specified
// then it returns the current environment for all keys in the testEnv variable.
func curEnv(keys ...string) map[string]string {
	env := make(map[string]string)
	if len(keys) > 0 {
		for _, key := range keys {
			if val, ok := os.LookupEnv(key); ok {
				env[key] = val
			}
		}
	} else {
		for key := range testEnv {
			env[key] = os.Getenv(key)
		}
	}

	return env
}

// Sets the environment variables from the testEnv variable. If no keys are specified,
// then this function sets all environment variables from the testEnv.
func setEnv(keys ...string) {
	if len(keys) > 0 {
		for _, key := range keys {
			if val, ok := testEnv[key]; ok {
				os.Setenv(key, val)
			}
		}
	} else {
		for key, val := range testEnv {
			os.Setenv(key, val)
		}
	}
}

// Clears all environment variables to ensure a test environment with no environment.
func clearEnv() {
	for key := range testEnv {
		os.Unsetenv(key)
	}
}

// Cleanup helper function that can be run when the tests are complete to reset the
// environment back to its previous state before the test was run.
func cleanupEnv(keys ...string) func() {
	prevEnv := curEnv(keys...)
	return func() {
		for key, val := range prevEnv {
			if val != "" {
				os.Setenv(key, val)
			} else {
				os.Unsetenv(key)
			}
		}
	}
}
