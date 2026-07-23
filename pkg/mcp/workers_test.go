package mcp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/mcp"
)

func TestRefreshControllerWorker_skipsStaleGeneration(t *testing.T) {
	t.Parallel()
	t.Cleanup(daikon.ResetEpoch)

	daikon.BeginEpoch()
	current := daikon.BumpEpoch()

	err := mcp.RunRefreshControllerForTest(context.Background(), nil, 99, 1, mcp.RefreshControllerTask{
		Startup:    false,
		Generation: current - 1,
	})
	require.NoError(t, err)
	require.Equal(t, current, daikon.Epoch())
}
