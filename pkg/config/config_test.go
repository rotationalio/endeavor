package config_test

import (
	"os"
	"testing"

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
