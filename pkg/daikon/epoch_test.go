package daikon_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/daikon"
)

func TestEpoch_beginBumpStale(t *testing.T) {
	t.Cleanup(daikon.ResetEpoch)

	gen := daikon.BeginEpoch()
	require.NotZero(t, gen)
	require.Equal(t, gen, daikon.Epoch())
	require.False(t, daikon.IsStaleEpoch(gen))

	next := daikon.BumpEpoch()
	require.Equal(t, gen+1, next)
	require.True(t, daikon.IsStaleEpoch(gen))
	require.False(t, daikon.IsStaleEpoch(next))
}
