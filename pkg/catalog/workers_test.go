package catalog_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/daikon"
)

func TestSyncControllerWorker_skipsStaleGeneration(t *testing.T) {
	t.Parallel()
	t.Cleanup(daikon.ResetEpoch)

	daikon.BeginEpoch()
	current := daikon.BumpEpoch()

	err := catalog.RunSyncControllerForTest(context.Background(), nil, 99, 1, catalog.SyncControllerTask{
		Startup:    false,
		Generation: current - 1,
	})
	require.NoError(t, err)
	require.Equal(t, current, daikon.Epoch())
}
