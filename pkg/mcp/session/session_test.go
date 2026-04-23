package session_test

import (
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"go.rtnl.ai/endeavor/pkg/mcp/session"
)

// TestRunWithSessionRLock_noLiveSession checks that with no MCP connection stored, the callback
// does not run and the error is [session.ErrNoLiveSession].
func TestRunWithSessionRLock_noLiveSession(t *testing.T) {
	t.Parallel()

	var h session.Session

	v, err := session.RunWithSessionRLock(&h, func(*mcpsdk.ClientSession) (int, error) {
		return 42, nil
	})
	require.ErrorIs(t, err, session.ErrNoLiveSession)
	require.Zero(t, v, "callback must not run when there is no connection")
}

// TestRunWithSessionRLock_nilHolder checks that passing a nil [*session.Session] returns a fixed error.
func TestRunWithSessionRLock_nilHolder(t *testing.T) {
	t.Parallel()

	_, err := session.RunWithSessionRLock((*session.Session)(nil), func(*mcpsdk.ClientSession) (int, error) { return 0, nil })
	require.Error(t, err)
	require.EqualError(t, err, "session: nil *Session")
}

// TestRunWithSessionRLock_liveSession runs op under read lock when a session pointer is installed.
// Uses a zero-value [*mcpsdk.ClientSession] (valid for ID and read-only paths; do not Close).
func TestRunWithSessionRLock_liveSession(t *testing.T) {
	t.Parallel()

	var h session.Session
	cs := new(mcpsdk.ClientSession)
	session.SetClientSessionForTest(&h, cs)
	t.Cleanup(func() { session.SetClientSessionForTest(&h, nil) })

	wantErr := errors.New("from-op")
	v, err := session.RunWithSessionRLock(&h, func(s *mcpsdk.ClientSession) (int, error) {
		require.Same(t, cs, s, "op must receive the installed session pointer")
		return 7, wantErr
	})
	require.ErrorIs(t, err, wantErr)
	require.Equal(t, 7, v)
}

// TestRunWithSessionSnapshot_noLiveSession mirrors [TestRunWithSessionRLock_noLiveSession] for the snapshot helper.
func TestRunWithSessionSnapshot_noLiveSession(t *testing.T) {
	t.Parallel()

	var h session.Session

	err := session.RunWithSessionSnapshot(&h, func(*mcpsdk.ClientSession) error {
		return errors.New("op must not run")
	})
	require.ErrorIs(t, err, session.ErrNoLiveSession)
}

// TestRunWithSessionSnapshot_nilHolder checks a nil [*session.Session] for the snapshot helper.
func TestRunWithSessionSnapshot_nilHolder(t *testing.T) {
	t.Parallel()

	err := session.RunWithSessionSnapshot((*session.Session)(nil), func(*mcpsdk.ClientSession) error { return nil })
	require.Error(t, err)
	require.EqualError(t, err, "session: nil *Session")
}

// TestRunWithSessionSnapshot_liveSession runs op after releasing the read lock when a session is installed.
func TestRunWithSessionSnapshot_liveSession(t *testing.T) {
	t.Parallel()

	var h session.Session
	cs := new(mcpsdk.ClientSession)
	session.SetClientSessionForTest(&h, cs)
	t.Cleanup(func() { session.SetClientSessionForTest(&h, nil) })

	wantErr := io.ErrUnexpectedEOF
	err := session.RunWithSessionSnapshot(&h, func(s *mcpsdk.ClientSession) error {
		require.Same(t, cs, s)
		return wantErr
	})
	require.ErrorIs(t, err, wantErr)
}

// TestRunWithSessionExclusive_CloseAndClear checks the write-lock callback on an empty Session,
// and that a nil Session pointer returns a fixed error.
func TestRunWithSessionExclusive_CloseAndClear(t *testing.T) {
	t.Parallel()

	var h session.Session

	err := session.RunWithSessionExclusive(&h, func(e *session.ExclusiveSession) error {
		require.Nil(t, e.Session(), "expected no live connection")
		e.CloseAndClear()
		return nil
	})
	require.NoError(t, err)

	err = session.RunWithSessionExclusive((*session.Session)(nil), func(*session.ExclusiveSession) error { return nil })
	require.Error(t, err)
	require.EqualError(t, err, "session: nil *Session")
}

// TestRunWithSessionExclusive_propagatesOpError ensures errors from op are returned to the caller.
func TestRunWithSessionExclusive_propagatesOpError(t *testing.T) {
	t.Parallel()

	var h session.Session
	want := errors.New("exclusive-op")

	err := session.RunWithSessionExclusive(&h, func(*session.ExclusiveSession) error {
		return want
	})
	require.ErrorIs(t, err, want)
}

// TestSessionIDEquals_falseCases covers nil holder, empty id, and no live session.
func TestSessionIDEquals_falseCases(t *testing.T) {
	t.Parallel()

	var h session.Session
	require.False(t, session.SessionIDEquals(&h, "x"), "no connection")
	require.False(t, session.SessionIDEquals((*session.Session)(nil), "x"), "nil Session")
	require.False(t, session.SessionIDEquals(&h, ""), "empty id")
}

// TestSessionIDEquals_zeroValueSessionIDEmpty documents that a zero-value ClientSession reports an empty ID,
// so a non-empty id never matches without a real MCP connection (positive match is covered by integration tests).
func TestSessionIDEquals_zeroValueSessionIDEmpty(t *testing.T) {
	t.Parallel()

	var h session.Session
	cs := new(mcpsdk.ClientSession)
	session.SetClientSessionForTest(&h, cs)
	t.Cleanup(func() { session.SetClientSessionForTest(&h, nil) })

	require.Equal(t, "", cs.ID())
	require.False(t, session.SessionIDEquals(&h, "nonempty-will-not-match-zero-value-id"))
}

// Test_concurrentRLockAndExclusive stresses read vs write lock pairing for the race detector when the holder is empty.
func Test_concurrentRLockAndExclusive(t *testing.T) {
	t.Parallel()

	var h session.Session
	const n = 48
	var wg sync.WaitGroup
	wg.Add(n + 2)

	for range n {
		go func() {
			defer wg.Done()
			for range 40 {
				_, _ = session.RunWithSessionRLock(&h, func(*mcpsdk.ClientSession) (int, error) {
					return 0, nil
				})
			}
		}()
	}

	for range 2 {
		go func() {
			defer wg.Done()
			for range 25 {
				_ = session.RunWithSessionExclusive(&h, func(e *session.ExclusiveSession) error {
					e.CloseAndClear()
					return nil
				})
			}
		}()
	}

	wg.Wait()
}

// Test_concurrentRLockWhileLive runs many concurrent read-lock ops that invoke op with the same installed
// session pointer, alongside exclusive callbacks that only observe the holder (no Close on zero-value session).
func Test_concurrentRLockWhileLive(t *testing.T) {
	t.Parallel()

	var h session.Session
	cs := new(mcpsdk.ClientSession)
	session.SetClientSessionForTest(&h, cs)
	t.Cleanup(func() { session.SetClientSessionForTest(&h, nil) })

	const readers = 32
	const iters = 100
	var wg sync.WaitGroup
	var invocations atomic.Int64
	var wrongPtr atomic.Int32

	wg.Add(readers + 2)
	for range readers {
		go func() {
			defer wg.Done()
			for range iters {
				_, err := session.RunWithSessionRLock(&h, func(s *mcpsdk.ClientSession) (struct{}, error) {
					if s != cs {
						wrongPtr.Add(1)
					}
					invocations.Add(1)
					return struct{}{}, nil
				})
				if err != nil {
					wrongPtr.Add(1000)
				}
			}
		}()
	}

	for range 2 {
		go func() {
			defer wg.Done()
			for range 50 {
				_ = session.RunWithSessionExclusive(&h, func(e *session.ExclusiveSession) error {
					_ = e.Session()
					return nil
				})
			}
		}()
	}

	wg.Wait()
	require.Equal(t, int64(readers*iters), invocations.Load(), "every RLock op should invoke the callback")
	require.Zero(t, wrongPtr.Load(), "session pointer must stay stable for all readers")
}

// Test_concurrentSnapshotWhileLive runs concurrent snapshot ops that invoke op in parallel (read lock not held in op).
func Test_concurrentSnapshotWhileLive(t *testing.T) {
	t.Parallel()

	var h session.Session
	cs := new(mcpsdk.ClientSession)
	session.SetClientSessionForTest(&h, cs)
	t.Cleanup(func() { session.SetClientSessionForTest(&h, nil) })

	const workers = 24
	const iters = 80
	var wg sync.WaitGroup
	var invocations atomic.Int64
	var wrongPtr atomic.Int32

	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range iters {
				err := session.RunWithSessionSnapshot(&h, func(s *mcpsdk.ClientSession) error {
					if s != cs {
						wrongPtr.Add(1)
					}
					invocations.Add(1)
					return nil
				})
				if err != nil {
					wrongPtr.Add(1000)
				}
			}
		}()
	}

	wg.Wait()
	require.Equal(t, int64(workers*iters), invocations.Load())
	require.Zero(t, wrongPtr.Load())
}
