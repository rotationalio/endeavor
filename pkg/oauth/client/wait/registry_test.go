package wait_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/oauth/client/wait"
)

// Concurrent Complete calls for unknown OAuth state must return [wait.ErrUnknownOrExpiredState] with
// success=false and must not delete or corrupt entries for states that were actually registered.

// TestRegistry_ConcurrentComplete_unknownState hammers missing keys in parallel, then proves
// previously registered waits still complete exactly once with the right user data and code.
func TestRegistry_ConcurrentComplete_unknownState(t *testing.T) {
	// Setup — two legitimate waits registered alongside a fixed unknown key we will spam.
	r := wait.NewRegistry[int](time.Minute)
	chA := r.Register("state-a", 100)
	chB := r.Register("state-b", 200)

	// Exercise — many goroutines call Complete for a state that was never registered.
	const workers = 32
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range 64 {
				_, ok, err := r.Complete("nope", "x", "x", "")
				require.ErrorIs(t, err, wait.ErrUnknownOrExpiredState)
				require.False(t, ok)
			}
		})
	}
	wg.Wait()

	// Assert — real entries were not consumed; each completes once and replays fail closed.
	v, ok, err := r.Complete("state-a", "tok-a", "state-a", "")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 100, v)
	resA := <-chA
	require.NoError(t, resA.Err)
	require.Equal(t, "tok-a", resA.Code.Code)

	v2, ok2, err2 := r.Complete("state-b", "tok-b", "state-b", "")
	require.NoError(t, err2)
	require.True(t, ok2)
	require.Equal(t, 200, v2)
	resB := <-chB
	require.NoError(t, resB.Err)
	require.Equal(t, "tok-b", resB.Code.Code)

	_, ok3, err3 := r.Complete("state-a", "replay", "state-a", "")
	require.ErrorIs(t, err3, wait.ErrUnknownOrExpiredState)
	require.False(t, ok3)
}
