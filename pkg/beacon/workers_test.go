package beacon_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/beacon"
	"go.rtnl.ai/endeavor/pkg/daikon"
)

func TestBeaconRefreshWorker_skipsStaleGeneration(t *testing.T) {
	t.Parallel()
	t.Cleanup(daikon.ResetEpoch)

	daikon.BeginEpoch()
	current := daikon.BumpEpoch()

	err := beacon.RunBeaconRefreshForTest(context.Background(), 99, 1, beacon.BeaconRefreshTask{
		ZipPath:    "/tmp/tasks.zip",
		Generation: current - 1,
	})
	require.NoError(t, err)
	require.Equal(t, current, daikon.Epoch())
}
