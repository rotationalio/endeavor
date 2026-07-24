package daikon_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/radish"
)

// =============================================================================
// Tests
// =============================================================================

// TestLifecycleConcurrency stress-tests daikon lifecycle and public API under
// concurrent Init/Start/Shutdown and continuous Register/Enqueue/Schedule/Cancel
// calls. Run with -race. Each subtest performs a full init→start→shutdown cycle
// to verify Shutdown resets state for a clean re-init.
func TestLifecycleConcurrency(t *testing.T) {
	daikon.Shutdown()
	t.Cleanup(daikon.Shutdown)

	const cycles = 3
	for cycle := range cycles {
		t.Run(fmt.Sprintf("cycle-%d", cycle+1), func(t *testing.T) {
			runLifecycleCycle(t)
		})
	}
}

// =============================================================================
// Lifecycle concurrency — cycle driver
// =============================================================================

// runLifecycleCycle drives one lifecycle pass. Background hammer goroutines run
// for the entire cycle; the main goroutine advances an explicit phase tracker so
// we can assert each API call got the result expected for that phase.
func runLifecycleCycle(t *testing.T) {
	t.Helper()

	const (
		lifecycleRacers = 8  // concurrent Init/Start/Shutdown callers
		hammerWorkers   = 64 // concurrent hammer goroutines
	)

	tracker := &phaseTracker{}
	tracker.set(phaseUninitialized)

	log := &hammerLog{}
	stop := make(chan struct{})
	var hammerWG sync.WaitGroup

	// Hammers start before Init so we also cover the uninitialized window.
	hammerWG.Add(hammerWorkers)
	for i := range hammerWorkers {
		go func(workerID int) {
			defer hammerWG.Done()
			runHammer(stop, tracker, log, workerID)
		}(i)
	}
	defer func() {
		close(stop)
		hammerWG.Wait()
	}()

	cfg := testDaikonConfig(t)

	// -------------------------------------------------------------------------
	// Init: race multiple callers; only one should perform initialization.
	// -------------------------------------------------------------------------
	tracker.set(phaseInit)
	phaseGateDelay()

	initErrs := raceInit(t, cfg, lifecycleRacers)
	tracker.set(phaseInitialized)
	assertLifecycleOpRace(t, initErrs, daikon.ErrAlreadyInitialized, "Init")

	// Ensure the sleep worker is registered before Start. Hammers may have won
	// the race; either outcome means the worker is available.
	err := daikon.Register(&sleepWorker{})
	require.True(t, err == nil || strings.Contains(err.Error(), "already registered"),
		"register sleep worker: %v", err)

	// -------------------------------------------------------------------------
	// Start: race multiple callers; only one should start executors.
	// -------------------------------------------------------------------------
	tracker.set(phaseStarting)
	phaseGateDelay()

	startErrs := raceStart(t, lifecycleRacers)
	tracker.set(phaseRunning)
	assertLifecycleOpRace(t, startErrs, daikon.ErrAlreadyStarted, "Start")

	// Let tasks run while hammers keep pressure on the API.
	time.Sleep(time.Duration(1000+rand.Intn(1000)) * time.Millisecond)

	// -------------------------------------------------------------------------
	// Shutdown: race two callers; second should be a no-op. Then re-init works.
	// -------------------------------------------------------------------------
	tracker.set(phaseShutdown)
	phaseGateDelay()

	var shutdownWG sync.WaitGroup
	shutdownWG.Add(2)
	for range 2 {
		go func() {
			defer shutdownWG.Done()
			racerDelay()
			daikon.Shutdown()
		}()
	}
	shutdownWG.Wait()

	tracker.set(phasePostShutdown)

	// -------------------------------------------------------------------------
	// Assert every hammer observation matches the phase it saw at call time.
	// -------------------------------------------------------------------------
	assertHammerResults(t, log.snapshot())
}

// =============================================================================
// Lifecycle concurrency — lifecycle racers
// =============================================================================

// phaseGateDelay holds a phase label briefly so hammers are more likely to
// observe transition states before lifecycle racers run.
func phaseGateDelay() {
	time.Sleep(time.Duration(rand.Intn(15)) * time.Millisecond)
}

// racerDelay staggers concurrent lifecycle callers within a phase.
func racerDelay() {
	time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
}

// raceInit runs concurrent daikon.Init calls.
func raceInit(t *testing.T, cfg config.DaikonConfig, racers int) []error {
	t.Helper()

	errs := make([]error, racers)
	var wg sync.WaitGroup
	wg.Add(racers)
	for i := range racers {
		go func(i int) {
			defer wg.Done()
			racerDelay()
			errs[i] = daikon.Init(cfg)
		}(i)
	}
	wg.Wait()
	return errs
}

// raceStart runs concurrent daikon.Start calls.
func raceStart(t *testing.T, racers int) []error {
	t.Helper()

	errs := make([]error, racers)
	var wg sync.WaitGroup
	wg.Add(racers)
	for i := range racers {
		go func(i int) {
			defer wg.Done()
			racerDelay()
			errs[i] = daikon.Start()
		}(i)
	}
	wg.Wait()
	return errs
}

// assertLifecycleOpRace checks concurrent Init/Start results: exactly one caller
// should succeed (nil) and the rest should return wantLose.
func assertLifecycleOpRace(t *testing.T, errs []error, wantLose error, op string) {
	t.Helper()
	require.NotEmpty(t, errs)

	var successes int
	var failures []error
	for _, err := range errs {
		if err == nil {
			successes++
			continue
		}
		failures = append(failures, err)
	}

	require.Equal(t, 1, successes, "%s: expected exactly one successful caller", op)
	require.Len(t, failures, len(errs)-1, "%s: expected %d losing callers", op, len(errs)-1)

	for _, err := range failures {
		require.ErrorIs(t, err, wantLose, "%s: losing callers should return %v", op, wantLose)
	}
}

// =============================================================================
// Lifecycle concurrency — hammer workers
// =============================================================================

var hammerOps = []hammerOp{opRegister, opEnqueue, opSchedule, opCancel}

// runHammer loops until stop, randomly invoking daikon APIs and recording the
// test phase label at call time plus the returned error. Each goroutine uses its
// own RNG seed so they don't all make the same op sequence.
func runHammer(stop <-chan struct{}, tracker *phaseTracker, log *hammerLog, workerID int) {
	ctx := context.Background()
	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID)))

	var taskSeq atomic.Int64
	var knownIDs sync.Map

	for {
		select {
		case <-stop:
			return
		default:
		}

		phase := tracker.get()
		op := hammerOps[rng.Intn(len(hammerOps))]

		var err error
		switch op {
		case opRegister:
			err = daikon.Register(&sleepWorker{})

		case opEnqueue:
			n := int(taskSeq.Add(1))
			var id int64
			id, err = daikon.Enqueue(ctx, &sleepTask{N: n})
			if err == nil {
				knownIDs.Store(id, struct{}{})
			}

		case opSchedule:
			n := int(taskSeq.Add(1))
			when := time.Now().Add(time.Duration(50+rng.Intn(200)) * time.Millisecond)
			var id int64
			id, err = daikon.Schedule(ctx, &sleepTask{N: n}, when)
			if err == nil {
				knownIDs.Store(id, struct{}{})
			}

		case opCancel:
			// Pick any previously enqueued/scheduled ID; id 0 is fine when the map is empty.
			var id int64
			knownIDs.Range(func(key, _ any) bool {
				id = key.(int64)
				return false
			})
			err = daikon.Cancel(ctx, id)
		}

		log.add(hammerResult{op: op, phase: phase, err: err})
		time.Sleep(time.Duration(rng.Intn(5)) * time.Millisecond)
	}
}

// =============================================================================
// Lifecycle concurrency — result assertions
// =============================================================================

func assertHammerResults(t *testing.T, entries []hammerResult) {
	t.Helper()

	for _, entry := range entries {
		require.Truef(t, validHammerResult(entry),
			"unexpected %s during %s: %v", entry.op, entry.phase, entry.err)
	}
}

// validHammerResult encodes the expected (op, phase) → outcome rules. Transition
// phases (init, starting, shutdown) are lenient because callers may block on
// daikon's exclusive lock and complete after the phase label has moved on.
func validHammerResult(r hammerResult) bool {
	if r.err == nil {
		if acceptableSuccess(r.op, r.phase) {
			return true
		}

		// The phase label can lag the real daikon state during brief transitions.
		if r.phase == phaseInit || r.phase == phaseStarting || r.phase == phaseShutdown {
			return acceptableSuccess(r.op, phaseInitialized) ||
				acceptableSuccess(r.op, phaseRunning)
		}

		return false
	}

	switch r.phase {
	case phaseUninitialized, phasePostShutdown:
		return errors.Is(r.err, daikon.ErrNotInitialized)

	case phaseInitialized:
		return validInitializedError(r.op, r.err)

	case phaseRunning:
		return validRunningError(r.op, r.err)

	case phaseInit, phaseStarting, phaseShutdown:
		// Exclusive-lock phases: callers may block and finish in a later phase,
		// so accept any outcome that would be valid in any lifecycle phase.
		return validHammerResult(hammerResult{op: r.op, phase: phaseUninitialized, err: r.err}) ||
			validHammerResult(hammerResult{op: r.op, phase: phaseInitialized, err: r.err}) ||
			validHammerResult(hammerResult{op: r.op, phase: phaseRunning, err: r.err}) ||
			validHammerResult(hammerResult{op: r.op, phase: phasePostShutdown, err: r.err})

	default:
		return false
	}
}

// acceptableSuccess reports when a nil error is valid for a stable (non-transition) phase.
func acceptableSuccess(op hammerOp, phase lifecyclePhase) bool {
	switch phase {
	case phaseInitialized:
		return op == opRegister
	case phaseRunning:
		return op == opEnqueue || op == opSchedule || op == opCancel
	default:
		return false
	}
}

// validInitializedError covers the post-Init, pre-Start window: Register only.
func validInitializedError(op hammerOp, err error) bool {
	switch op {
	case opRegister:
		return errors.Is(err, radish.ErrRunning) ||
			strings.Contains(err.Error(), "already registered")
	default:
		return errors.Is(err, daikon.ErrNotStarted)
	}
}

// validRunningError covers the post-Start window: task ops allowed, Register rejected.
func validRunningError(op hammerOp, err error) bool {
	switch op {
	case opRegister:
		return errors.Is(err, radish.ErrRunning)
	case opCancel:
		// Cancel on unknown or completed IDs is fine.
		return true
	case opEnqueue, opSchedule:
		return errors.Is(err, daikon.ErrNotStarted) ||
			errors.Is(err, daikon.ErrNotInitialized) ||
			isSQLiteBusy(err)
	default:
		return false
	}
}

// isSQLiteBusy treats SQLITE_BUSY as acceptable under hammer load on the in-memory broker.
func isSQLiteBusy(err error) bool {
	return err != nil && strings.Contains(err.Error(), "database is locked")
}

// =============================================================================
// Lifecycle concurrency — test config
// =============================================================================

// testDaikonConfig returns an unmanaged in-memory sqlite config. Polling is
// deliberately slow so executors don't dequeue during the 1–2s running window.
func testDaikonConfig(t *testing.T) config.DaikonConfig {
	t.Helper()

	cfg := config.MockDaikonConfig()
	cfg.PollInterval = 30 * time.Second
	cfg.PollJitter = 1 * time.Millisecond
	return cfg
}

// =============================================================================
// Lifecycle concurrency — phase tracking
// =============================================================================

// lifecyclePhase is the test's expected daikon state. Daikon does not export its
// internal phase; the cycle driver sets this as it advances Init/Start/Shutdown.
type lifecyclePhase int

const (
	phaseUninitialized lifecyclePhase = iota
	phaseInit
	phaseInitialized
	phaseStarting
	phaseRunning
	phaseShutdown
	phasePostShutdown
)

func (p lifecyclePhase) String() string {
	switch p {
	case phaseUninitialized:
		return "uninitialized"
	case phaseInit:
		return "init"
	case phaseInitialized:
		return "initialized"
	case phaseStarting:
		return "starting"
	case phaseRunning:
		return "running"
	case phaseShutdown:
		return "shutdown"
	case phasePostShutdown:
		return "post-shutdown"
	default:
		return "unknown"
	}
}

type phaseTracker struct {
	mu sync.RWMutex
	p  lifecyclePhase
}

func (t *phaseTracker) set(p lifecyclePhase) {
	t.mu.Lock()
	t.p = p
	t.mu.Unlock()
}

func (t *phaseTracker) get() lifecyclePhase {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.p
}

// =============================================================================
// Lifecycle concurrency — hammer log
// =============================================================================

type hammerOp string

const (
	opRegister hammerOp = "register"
	opEnqueue  hammerOp = "enqueue"
	opSchedule hammerOp = "schedule"
	opCancel   hammerOp = "cancel"
)

// hammerResult is one observed API outcome tagged with the phase label at call time.
type hammerResult struct {
	op    hammerOp
	phase lifecyclePhase
	err   error
}

// hammerLog collects hammer outcomes for batch assertion at the end of the cycle.
type hammerLog struct {
	mu      sync.Mutex
	entries []hammerResult
}

func (l *hammerLog) add(r hammerResult) {
	l.mu.Lock()
	l.entries = append(l.entries, r)
	l.mu.Unlock()
}

func (l *hammerLog) snapshot() []hammerResult {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]hammerResult, len(l.entries))
	copy(out, l.entries)
	return out
}

// =============================================================================
// Lifecycle concurrency — radish fixtures
// =============================================================================

// sleepTask and sleepWorker are minimal radish fixtures so enqueue/schedule paths
// have a registered kind. Do sleeps briefly when an executor does pick up work.
type sleepTask struct {
	N int `json:"n"`
}

func (t *sleepTask) Kind() string { return "daikon.test.sleep" }

type sleepWorker struct {
	radish.WorkerDefaults[*sleepTask]
}

func (w *sleepWorker) Do(ctx context.Context, info *radish.TaskInfo[*sleepTask]) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}
