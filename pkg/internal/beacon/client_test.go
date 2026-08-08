package beacon_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/internal/beacon"
)

// TestFetchFixtures verifies Beacon fixture fetch behavior over HTTP.
func TestFetchFixtures(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		var gotPath, gotVersion, gotUser, gotPass string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotVersion = r.URL.Query().Get("endeavor_version")
			gotUser, gotPass, _ = r.BasicAuth()
			_, _ = w.Write([]byte("zip-bytes"))
		}))
		t.Cleanup(srv.Close)

		client, err := beacon.NewWithHTTPClient(testConfig(srv.URL), srv.Client())
		require.NoError(t, err)

		data, err := client.FetchCompassFixtures(context.Background())
		require.NoError(t, err)
		require.Equal(t, []byte("zip-bytes"), data)
		require.Equal(t, "/v1/compass", gotPath)
		expectedVersion, _, _ := strings.Cut(pkg.Version(false), "+")
		require.Equal(t, expectedVersion, gotVersion)
		require.Equal(t, "beacon", gotUser)
		require.Equal(t, "secret", gotPass)
	})

	t.Run("NonSuccess", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "nope", http.StatusBadGateway)
		}))
		t.Cleanup(srv.Close)

		client, err := beacon.NewWithHTTPClient(testConfig(srv.URL), srv.Client())
		require.NoError(t, err)

		_, err = client.FetchCompassFixtures(context.Background())
		require.Error(t, err)
	})
}

// testConfig returns a valid Beacon config for client tests.
func testConfig(base string) config.BeaconConfig {
	return config.BeaconConfig{
		URL: base,
		TTL: time.Minute,
		Credentials: credentials.Config{
			Type:     "basic",
			Username: "beacon",
			Password: "secret",
		},
	}
}
