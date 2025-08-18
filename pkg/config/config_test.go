package config_test

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
)

var testEnv = map[string]string{
	"ENDEAVOR_MAINTENANCE":            "true",
	"ENDEAVOR_MODE":                   "debug",
	"ENDEAVOR_LOG_LEVEL":              "debug",
	"ENDEAVOR_DATABASE_URL":           "bolt:///tmp/documents.db",
	"ENDEAVOR_BIND_ADDR":              ":8000",
	"ENDEAVOR_ORIGIN":                 "https://example.com",
	"ENDEAVOR_ALLOW_ORIGINS":          "https://example.com,https://auth.example.com,https://db.example.com",
	"ENDEAVOR_DOCS_NAME":              "Endeavor API Docs",
	"ENDEAVOR_AUTH_QUARTERDECK_URL":   "https://auth.example.com",
	"ENDEAVOR_AUTH_AUDIENCE":          "https://example.com",
	"ENDEAVOR_INFERENCE_ENDPOINT_URL": "http://openai.example.com",
	"ENDEAVOR_INFERENCE_API_KEY":      "apikey",
	"ENDEAVOR_RADISH_WORKERS":         "8",
	"ENDEAVOR_RADISH_QUEUE_SIZE":      "100",
}

func TestConfig(t *testing.T) {
	// Set required environment variables
	t.Cleanup(cleanupEnv())
	setEnv()

	conf, err := config.New()
	require.NoError(t, err, "could not process config from environment")
	require.True(t, conf.Maintenance)
	require.Equal(t, testEnv["ENDEAVOR_MODE"], conf.Mode)
	require.Equal(t, testEnv["ENDEAVOR_LOG_LEVEL"], conf.LogLevel.String())
	require.Equal(t, testEnv["ENDEAVOR_DATABASE_URL"], conf.DatabaseURL)
	require.Equal(t, testEnv["ENDEAVOR_BIND_ADDR"], conf.BindAddr)
	require.Equal(t, testEnv["ENDEAVOR_ORIGIN"], conf.Origin)
	require.Equal(t, []string{"https://example.com", "https://auth.example.com", "https://db.example.com"}, conf.AllowOrigins)
	require.Equal(t, testEnv["ENDEAVOR_DOCS_NAME"], conf.DocsName)
	require.Equal(t, testEnv["ENDEAVOR_AUTH_QUARTERDECK_URL"], conf.Auth.QuarterdeckURL)
	require.Equal(t, testEnv["ENDEAVOR_AUTH_AUDIENCE"], conf.Auth.Audience)
	require.Equal(t, testEnv["ENDEAVOR_INFERENCE_ENDPOINT_URL"], conf.Inference.EndpointURL)
	require.Equal(t, testEnv["ENDEAVOR_INFERENCE_API_KEY"], conf.Inference.APIKey)
	require.Equal(t, 8, conf.Radish.Workers)
	require.Equal(t, 100, conf.Radish.QueueSize)

	// A processed config should not be zero valued
	require.False(t, conf.IsZero(), "processed config should not be zero valued")
}

func TestIsZero(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		conf := config.Config{}
		require.True(t, conf.IsZero(), "new config should be zero valued")
	})

	t.Run("Unprocessed", func(t *testing.T) {
		// An unprocessed config should be zero-valued even with data
	})

	t.Run("Marked", func(t *testing.T) {
		// A marked valid config should not be zero-valued
	})
}

func TestMark(t *testing.T) {
	// Ensure that only valid configs are markable without error and any errors return
	// a config that is zero-valued.
}

func TestValidate(t *testing.T) {
	// Create a set of test cases of populated configs (without nested configs) that
	// have one field that is not valid, and test valid vs. invalid at the config level.
}

func TestCookieDomain(t *testing.T) {
	// Test origins for http://example.com, https://example.com, https://auth.example.com
	// http://localhost:8000, etc.
}

func TestCookieDomains(t *testing.T) {
	// Test https://example.com, https://auth.example.com, https://db.example.com
	// Test http://localhost:8000, http://localhost:8888, http://localhost:4444
}

func TestAuthConfigValidate(t *testing.T) {
	// Create a valid test case and test it.

	// Create a list of auth configs where only one field is invalid and test the error case is correct.
}

func TestAuthURLs(t *testing.T) {
	t.Run("Config", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
	})

	t.Run("LoginURL", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
	})

	t.Run("LogoutURL", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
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

	// Create a list of Inference configs where only one field is invalid and test the error case is correct.
}

func TestRadishConfigValidate(t *testing.T) {
	// Create a valid test case and test it.

	// Create a list of Radish configs where only one field is invalid and test the error case is correct.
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
