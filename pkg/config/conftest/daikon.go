package conftest

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/store"
)

// InstallDaikon initializes the global daikon queue for tests. When start is true,
// [daikon.Start] is called so enqueued tasks run.
//
// Pass [config.MockDaikonConfig] for cfg when store is nil (in-memory mock broker).
// Production-shaped tests can pass a loaded [config.DaikonConfig] with a real store.
func InstallDaikon(t *testing.T, cfg config.DaikonConfig, start bool, st *store.Store) {
	t.Helper()

	require.NoError(t, daikon.Init(cfg, st))
	t.Cleanup(daikon.Shutdown)
	if start {
		require.NoError(t, daikon.Start())
	}
}
