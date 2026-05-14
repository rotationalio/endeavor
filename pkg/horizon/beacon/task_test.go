package beacon_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon/beacon"
)

// TestStartBackgroundRefreshDisabled verifies disabled refresh configurations are no-ops.
func TestStartBackgroundRefreshDisabled(t *testing.T) {
	t.Cleanup(config.Reset)
	ctx := context.Background()

	t.Run("loader disabled", func(t *testing.T) {
		// Task loader off; ZIP path set but irrelevant when loader is disabled.
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = false
		conf.Tasks.LoaderPath = "compass.zip"
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		// StartRefresh succeeds without scheduling work (no queue).
		require.NoError(t, beacon.StartRefresh(ctx, nil, nil))
	})

	t.Run("loader off with beacon configured", func(t *testing.T) {
		// Loader still off even though Beacon URL is set.
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = false
		conf.Tasks.LoaderPath = "compass.zip"
		conf.Tasks.Beacon = testConfig("http://beacon.example.com")
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		// Same no-op path as loader disabled.
		require.NoError(t, beacon.StartRefresh(ctx, nil, nil))
	})

	t.Run("beacon refresh disabled zero ttl", func(t *testing.T) {
		// Loader on and Beacon configured, but TTL 0 disables periodic refresh.
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = true
		conf.Tasks.LoaderPath = "compass.zip"
		b := testConfig("http://beacon.example.com")
		b.BeaconTTL = 0
		conf.Tasks.Beacon = b
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		// TTL 0 disables refresh, so StartRefresh exits before requiring a queue.
		require.NoError(t, beacon.StartRefresh(ctx, nil, nil))
	})

	t.Run("refresh enabled requires queue", func(t *testing.T) {
		// Loader on, Beacon TTL non-zero, but no queue passed to StartRefresh.
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = true
		conf.Tasks.LoaderPath = "compass.zip"
		conf.Tasks.Beacon = testConfig("http://beacon.example.com")
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		// StartRefresh rejects missing queue when refresh would run.
		require.ErrorIs(t, beacon.StartRefresh(ctx, nil, nil), beacon.ErrNilRefreshQueue)
	})
}
