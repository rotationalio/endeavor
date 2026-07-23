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
// Pass [config.MockDaikonConfig] for unmanaged in-memory sqlite. When cfg.ManagedDB
// is true, st must be non-nil and is used to set cfg.Conn before [daikon.Init].
func InstallDaikon(t *testing.T, cfg config.DaikonConfig, start bool, st *store.Store) {
	t.Helper()

	if cfg.ManagedDB {
		require.NotNil(t, st, "managed daikon config requires a store")
		conn, err := st.SQLDB()
		require.NoError(t, err)
		cfg.Conn = conn
	}

	require.NoError(t, daikon.Init(cfg))
	t.Cleanup(daikon.Shutdown)
	if start {
		require.NoError(t, daikon.Start())
	}
}
