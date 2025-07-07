package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/stretchr/testify/require"
)

var testEnv = map[string]string{
	"ENDEAVOR_MAINTENANCE":                "true",
	"ENDEAVOR_MODE":                       "debug",
	"ENDEAVOR_LOG_LEVEL":                  "debug",
	"ENDEAVOR_DATABASE_URL":               "sqlite3:///tmp/endeavor.db",
	"ENDEAVOR_DOCUMENTS_URL":              "bolt:///tmp/documents.db",
	"ENDEAVOR_WEB_ENABLED":                "true",
	"ENDEAVOR_WEB_API_ENABLED":            "true",
	"ENDEAVOR_WEB_UI_ENABLED":             "true",
	"ENDEAVOR_WEB_BIND_ADDR":              ":8000",
	"ENDEAVOR_WEB_ORIGIN":                 "http://localhost:8000",
	"ENDEAVOR_WEB_AUTH_KEYS":              `{"key1":"/path/to/key1", "key2":"/path/to/key2"}`,
	"ENDEAVOR_WEB_AUTH_AUDIENCE":          "http://localhost:8000",
	"ENDEAVOR_WEB_AUTH_ISSUER":            "http://localhost:8000",
	"ENDEAVOR_WEB_AUTH_COOKIE_DOMAIN":     "localhost",
	"ENDEAVOR_WEB_AUTH_ACCESS_TOKEN_TTL":  "1h",
	"ENDEAVOR_WEB_AUTH_REFRESH_TOKEN_TTL": "2h",
	"ENDEAVOR_WEB_AUTH_TOKEN_OVERLAP":     "-15m",
	"ENDEAVOR_WEB_DOCS_NAME":              "Endeavor API Docs",
	"ENDEAVOR_TASKS_APP_NAME":             "launchpad",
	"ENDEAVOR_TASKS_BROKER_URL":           "amqp://localhost:5672",
	"ENDEAVOR_TASKS_BACKEND_URL":          "amqp://localhost:5672",
	"ENDEAVOR_TASKS_NUM_WORKERS":          "1",
	"ENDEAVOR_TASKS_TASK_INTERVAL":        "1s",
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
	require.Equal(t, testEnv["ENDEAVOR_DOCUMENTS_URL"], conf.DocumentsURL)
	require.True(t, conf.Web.Enabled)
	require.True(t, conf.Web.APIEnabled)
	require.True(t, conf.Web.UIEnabled)
	require.Equal(t, testEnv["ENDEAVOR_WEB_BIND_ADDR"], conf.Web.BindAddr)
	require.Equal(t, testEnv["ENDEAVOR_WEB_ORIGIN"], conf.Web.Origin)
	require.Len(t, conf.Web.Auth.Keys, 2)
	require.Equal(t, testEnv["ENDEAVOR_WEB_AUTH_AUDIENCE"], conf.Web.Auth.Audience)
	require.Equal(t, testEnv["ENDEAVOR_WEB_AUTH_ISSUER"], conf.Web.Auth.Issuer)
	require.Equal(t, testEnv["ENDEAVOR_WEB_AUTH_COOKIE_DOMAIN"], conf.Web.Auth.CookieDomain)
	require.Equal(t, time.Hour, conf.Web.Auth.AccessTokenTTL)
	require.Equal(t, 2*time.Hour, conf.Web.Auth.RefreshTokenTTL)
	require.Equal(t, -15*time.Minute, conf.Web.Auth.TokenOverlap)
	require.Equal(t, testEnv["ENDEAVOR_WEB_DOCS_NAME"], conf.Web.DocsName)
	require.Equal(t, testEnv["ENDEAVOR_TASKS_APP_NAME"], conf.Tasks.AppName)
	require.Equal(t, testEnv["ENDEAVOR_TASKS_BROKER_URL"], conf.Tasks.BrokerURL)
	require.Equal(t, testEnv["ENDEAVOR_TASKS_BACKEND_URL"], conf.Tasks.BackendURL)
	require.Equal(t, time.Second, conf.Tasks.TaskInterval)
	require.Equal(t, 1, conf.Tasks.NumWorkers)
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
