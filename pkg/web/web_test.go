package web_test

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/stretchr/testify/require"
)

func TestServerEnabled(t *testing.T) {
	t.Run("TestAPIEnabled", func(t *testing.T) {
		// Test case when API is enabled
		conf := config.Config{
			Mode: gin.TestMode,
			Web: config.WebConfig{
				Enabled:    true,
				APIEnabled: true,
				UIEnabled:  false,
				BindAddr:   ":8080",
				Origin:     "http://localhost:8080",
			},
			DatabaseURL:  "mock:///",
			DocumentsURL: "mock:///",
			Inference: config.InferenceConfig{
				EndpointURL: "mock://",
				APIKey:      "apikey",
			},
			Radish: config.RadishConfig{
				Workers:   2,
				QueueSize: 10,
			},
		}
		require.NoError(t, conf.Validate(), "config should be valid")

		server, err := web.New(conf)
		require.NoError(t, err, "could not create web server")

		err = server.Serve(nil)
		require.NoError(t, err, "could not serve web server")
		defer server.Shutdown()

		// Test status route
		resp, err := http.DefaultClient.Get("http://localhost:8080/v1/status")
		require.NoError(t, err, "could not make request to status route")
		require.Equal(t, http.StatusOK, resp.StatusCode, "expected status code 200 OK")
	})
}
