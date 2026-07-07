package store

import (
	"database/sql"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

// TestTxnWithRowLock_SmokeNoPanic is a small real-code smoke test for the
// fallback withRowLock path.
func TestTxnWithRowLock_SmokeNoPanic(t *testing.T) {
	tx := &Txn{}

	cases := []struct {
		name        string
		keyElements []sql.NamedArg
	}{
		{
			name:        "no key elements",
			keyElements: nil,
		},
		{
			name: "single ulid key",
			keyElements: []sql.NamedArg{
				sql.Named("id", ulid.MakeSecure()),
			},
		},
		{
			name: "composite keys",
			keyElements: []sql.NamedArg{
				sql.Named("namespace", "app"),
				sql.Named("id", ulid.MakeSecure()),
			},
		},
		{
			name: "mixed key value types",
			keyElements: []sql.NamedArg{
				sql.Named("nil", nil),
				sql.Named("bytes", []byte("cipher")),
				sql.Named("text", "value"),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			callCount := 0
			err := tx.withRowLock([]byte("smoke"), func(*Txn) error {
				callCount++
				return nil
			}, tc.keyElements...)
			require.NoError(t, err)
			require.Equal(t, 1, callCount)
		})
	}
}

// TestRowLockKey_SmokeDeterministic verifies that rowLockKey is stable for the
// same inputs in different orders.
func TestRowLockKey_SmokeDeterministic(t *testing.T) {
	scope := []byte("smoke")
	uid := ulid.MakeSecure()
	keyElementsA := []sql.NamedArg{
		sql.Named("namespace", "app"),
		sql.Named("id", uid),
		sql.Named("version", "v1"),
		sql.Named("tenant", "acme"),
	}
	keyElementsB := []sql.NamedArg{
		sql.Named("tenant", "acme"),
		sql.Named("version", "v1"),
		sql.Named("id", uid),
		sql.Named("namespace", "app"),
	}
	keyElementsC := []sql.NamedArg{
		sql.Named("tenant", "acme"),
		sql.Named("id", uid),
		sql.Named("version", "v1"),
		sql.Named("namespace", "app"),
	}

	a := lockKey(scope, keyElementsA...)
	b := lockKey(scope, keyElementsB...)
	c := lockKey(scope, keyElementsC...)
	require.Equal(t, a, b)
	require.Equal(t, a, c)
}

// TestTxnWithRowLock_SmokeConcurrentOrderNormalization verifies multiple
// concurrent lock attempts with reversed keyElement ordering are serialized onto
// the same lock identity.
func TestTxnWithRowLock_SmokeConcurrentOrderNormalization(t *testing.T) {
	tx := &Txn{}
	scope := []byte("smoke")
	workers := 16
	iterations := 50
	uid := ulid.MakeSecure()
	keyElements := []sql.NamedArg{
		sql.Named("namespace", "app"),
		sql.Named("id", uid),
		sql.Named("version", "v1"),
		sql.Named("tenant", "acme"),
	}

	var (
		counter int
		wg      sync.WaitGroup
	)
	start := make(chan struct{})
	errs := make(chan error, workers)

	run := func(worker int) {
		defer wg.Done()
		// Randomize the keyElements order for each worker to verify that the
		// fallback withRowLock path normalizes the order of keyElements.
		r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(worker)))
		shuffled := append([]sql.NamedArg(nil), keyElements...)
		r.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		// Wait for all workers to start before proceeding to avoid race conditions.
		<-start
		// Run the lock operation for the given number of iterations with
		// sleeps to simulate concurrent operations.
		for i := 0; i < iterations; i++ {
			if err := tx.withRowLock(scope, func(*Txn) error {
				current := counter
				time.Sleep(time.Duration(r.Intn(41)+10) * time.Microsecond) // 10-50 microseconds
				counter = current + 1
				return nil
			}, shuffled...); err != nil {
				errs <- err
				return
			}
		}
	}

	// Launch worker goroutines to increment the counter concurrently under row lock.
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go run(i)
	}
	// Signal all workers to start as soon as they are ready.
	close(start)

	// Set up a channel to detect when all workers have completed.
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	// Wait for all workers to finish, or fail the test if it takes too long.
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for concurrent withRowLock workers")
	}
	// Close the error channel since no more errors will be sent.
	close(errs)

	// Assert that no worker returned an error.
	for err := range errs {
		require.NoError(t, err)
	}

	// All increments should be serialized correctly and count should match.
	require.Equal(t, workers*iterations, counter)
}
