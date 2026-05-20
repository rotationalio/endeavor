package coffer_test

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	perrors "go.rtnl.ai/x/purser/errors"
)

// TestInit_Success_SetsDefault wires keyring, hold, and purser for round-trips.
func TestInit_Success_SetsDefault(t *testing.T) {
	// Arrange for ResetForTest to be called after the test to restore global state
	t.Cleanup(coffer.ResetForTest)

	// Create a mock store and config with a single test password/key
	st := openMock(t)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error { return nil }
	wireMockSecretsMemHold(t, st)

	// Initialize the coffer global default with the mock store and config
	require.NoError(t, coffer.Init(st, cfg))

	// Confirm the singleton was set as expected
	p, ok := coffer.Default()
	require.True(t, ok)
	require.NotNil(t, p)

	// Try a simple round-trip store/retrieve through the default coffer
	const ns = "app"
	id, err := p.Store(context.Background(), ns, []byte("hello"))
	require.NoError(t, err)

	got, err := p.Retrieve(context.Background(), ns, id)
	require.NoError(t, err)
	require.Equal(t, []byte("hello"), got)
}

// TestInit_NilStore returns [ErrInit] and [ErrNilStore].
func TestInit_NilStore(t *testing.T) {
	t.Cleanup(coffer.ResetForTest)

	err := coffer.Init(nil, config.CofferConfig{})
	require.ErrorIs(t, err, coffer.ErrInit)
	require.ErrorIs(t, err, coffer.ErrNilStore)
}

// TestInit_KeyringFailure_WrapsErrInit when listing coffer_keys fails.
func TestInit_KeyringFailure_WrapsErrInit(t *testing.T) {
	t.Cleanup(coffer.ResetForTest)

	st := openMock(t)
	listErr := errors.New("list failed")
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return nil, listErr
	}

	err := coffer.Init(st, config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}})
	require.ErrorIs(t, err, coffer.ErrInit)
	require.ErrorIs(t, err, coffer.ErrKeyringList)
}

// TestInit_HoldFailure_WrapsErrInit mirrors Init hold wiring for nil resolver.
func TestInit_HoldFailure_WrapsErrInit(t *testing.T) {
	st := openMock(t)
	err := coffer.InitHoldForTest(st, nil)
	require.ErrorIs(t, err, coffer.ErrInit)
	require.ErrorIs(t, err, perrors.ErrInvalidNewArgs)
}

// TestDefault_BeforeInit returns false when the singleton is unset.
func TestDefault_BeforeInit(t *testing.T) {
	coffer.ResetForTest()
	p, ok := coffer.Default()
	require.False(t, ok)
	require.Nil(t, p)
}

// TestMustDefault_BeforeInit_Panics when Init has not run.
func TestMustDefault_BeforeInit_Panics(t *testing.T) {
	coffer.ResetForTest()
	require.PanicsWithValue(t, "coffer: not initialized", func() {
		_ = coffer.MustDefault()
	})
}

// TestInit_Concurrent_NoRace runs concurrent [coffer.Init] and [coffer.Default] callers
// against the package singleton (intended for go test -race).
func TestInit_Concurrent_NoRace(t *testing.T) {
	t.Cleanup(coffer.ResetForTest)

	// Set up a mock store and single valid key.
	st := openMock(t)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}
	row := rowFromPasswordHex(t, 1, testPasswordHex(t))
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row}, nil
	}
	wireMockSecretsMemHold(t, st)

	// Start several Init and Default readers in parallel.
	const (
		initWorkers = 4 // Number of concurrent Init() calls.
		readWorkers = 8 // Number of concurrent Default() reader goroutines.
	)
	var (
		initOK  atomic.Int32 // Count of successful Init() invocations.
		readHit atomic.Int32 // Count of Default() calls that saw a set purser.
		done    atomic.Bool  // Set when all Init() goroutines finish.
		wg      sync.WaitGroup
		start   sync.WaitGroup // Used to synchronize goroutine start.
	)
	start.Add(1)

	// Launch Init workers. When all have succeeded, mark as done.
	for range initWorkers {
		wg.Go(func() {
			start.Wait()
			if err := coffer.Init(st, cfg); err == nil {
				if initOK.Add(1) == initWorkers {
					done.Store(true)
				}
			}
		})
	}

	// Launch Default() reader goroutines to observe the singleton during Init races.
	for range readWorkers {
		wg.Go(func() {
			start.Wait()
			// Continue reading until all inits complete and at least one success observed.
			for !done.Load() || readHit.Load() == 0 {
				if _, ok := coffer.Default(); ok {
					readHit.Add(1)
				}
				runtime.Gosched()
			}
		})
	}

	// Release all goroutines simultaneously.
	start.Done()
	wg.Wait()

	// All Inits must have succeeded.
	require.Equal(t, int32(initWorkers), initOK.Load(), "every concurrent Init should succeed with keys already on disk")
	// Default must have been observable during the race.
	require.Positive(t, readHit.Load(), "expected Default to observe an initialized purser during overlap")

	// Smoke test: after concurrency settles, storing and retrieving with singleton purser works.
	p := coffer.MustDefault()
	const ns = "app"
	id, err := p.Store(context.Background(), ns, []byte("concurrent-init"))
	require.NoError(t, err)

	got, err := p.Retrieve(context.Background(), ns, id)
	require.NoError(t, err)
	require.Equal(t, []byte("concurrent-init"), got)
}

// TestInit_Replaces_Default verifies a second Init replaces the package default
// purser instance.
func TestInit_Replaces_Default(t *testing.T) {
	t.Cleanup(coffer.ResetForTest)

	st := openMock(t)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error { return nil }
	wireMockSecretsMemHold(t, st)

	require.NoError(t, coffer.Init(st, cfg))
	p1, ok := coffer.Default()
	require.True(t, ok)

	// Second Init with gen 1 already on disk re-wires a fresh purser.
	row := rowFromPasswordHex(t, 1, testPasswordHex(t))
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row}, nil
	}
	require.NoError(t, coffer.Init(st, cfg))

	p2, ok := coffer.Default()
	require.True(t, ok)
	require.NotSame(t, p1, p2, "Init should replace the package default purser")
}
