package web_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store/kv"
	"github.com/rotationalio/endeavor/pkg/store/sql"
	"github.com/rotationalio/endeavor/pkg/tasks"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/stretchr/testify/require"
)

func TestServerEnabled(t *testing.T) {
	s, _ := sql.Open("mock:///")
	d, _ := kv.Open("mock:///")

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
			Tasks: config.TaskConfig{
				AppName:      "endeavor",
				BrokerURL:    "mock://",
				BackendURL:   "mock://",
				NumWorkers:   1,
				TaskInterval: 100 * time.Millisecond,
			},
		}
		require.NoError(t, conf.Validate(), "config should be valid")

		tc, err := tasks.New(conf.Tasks)
		require.NoError(t, err, "could not create task client")

		server, err := web.New(conf, s, d, tc)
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
