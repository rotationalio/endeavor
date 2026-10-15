package beacon_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/internal/beacon"
)

// TestStartBackgroundRefreshDisabled verifies disabled refresh configurations are no-ops.
func TestStartBackgroundRefreshDisabled(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	t.Cleanup(config.Reset)
	t.Cleanup(func() { beacon.Shutdown() })
	ctx := context.Background()

	t.Run("loader disabled", func(t *testing.T) {
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = false
		conf.Tasks.LoaderPath = "compass.zip"
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		require.NoError(t, beacon.Start(ctx))
	})

	t.Run("loader off with beacon configured", func(t *testing.T) {
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = false
		conf.Tasks.LoaderPath = "compass.zip"
		conf.Tasks.Beacon = testConfig("http://beacon.example.com")
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		require.NoError(t, beacon.Start(ctx))
	})

	t.Run("beacon refresh disabled zero ttl", func(t *testing.T) {
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = true
		conf.Tasks.LoaderPath = "compass.zip"
		b := testConfig("http://beacon.example.com")
		b.TTL = 0
		conf.Tasks.Beacon = b
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		require.NoError(t, beacon.Start(ctx))
	})

	t.Run("refresh enabled requires daikon", func(t *testing.T) {
		conf := conftest.Unmarked()
		conf.Tasks.EnableLoader = true
		conf.Tasks.LoaderPath = "compass.zip"
		conf.Tasks.Beacon = testConfig("http://beacon.example.com")
		marked, err := conf.Mark()
		require.NoError(t, err)
		require.NoError(t, config.Set(marked))

		require.ErrorIs(t, beacon.Start(ctx), daikon.ErrNotInitialized)
	})
}
