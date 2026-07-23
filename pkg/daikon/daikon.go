// Package daikon provides Endeavor's global background task queue built on
// [go.rtnl.ai/radish].
//
// # Overview
//
// Daikon owns a single process-wide [*radish.Radish] instance. Domain packages
// (mcp, beacon, and others) register their own workers during package-specific
// Initialize functions and enqueue work through [Enqueue] or [Schedule].
//
// # Production lifecycle
//
//  1. Load [config.DaikonConfig] via [config.LoadDaikonConfig] (RADISH_* env vars).
//  2. [Init] with a non-nil [store.Store] — uses managed DB via [store.Store.SQLDB].
//  3. Domain packages call [Register] from their Initialize hooks.
//  4. [Start] runs the Radish executor pool (call once before enqueueing work).
//  5. [Shutdown] stops executors and resets state for tests.
//
// Example in server startup:
//
//	conf, err := config.LoadDaikonConfig()
//	if err := daikon.Init(ctx, conf, store); err != nil { ... }
//	mcp.Initialize(store) // registers worker
//	beacon.Initialize(reloadRoutes) // registers worker
//	// later in Serve:
//	if err := daikon.Start(); err != nil { ... } // no more workers can be registered
//	// later in Shutdown:
//	if err := daikon.Shutdown(); err != nil { ... }
//
// # Tests
//
// Pass nil for store and use [config.MockDaikonConfig] (mock:// broker). The conftest
// helper [go.rtnl.ai/endeavor/pkg/config/conftest.InstallDaikon] wraps this pattern.
//
// # Registering workers
//
// Workers must be registered after [Init] and before [Start]:
//
//		type myTask struct{ ID string `json:"id"` }
//		func (t *myTask) Kind() string { return "my.task" }
//
//		type myWorker struct {
//		    radish.WorkerDefaults[*myTask]
//		}
//		func (w *myWorker) Do(ctx context.Context, info *radish.TaskInfo[*myTask]) error {
//		    return nil
//		}
//
//	 // after daikon is initialized but before it is started:
//		if err := daikon.Register(&myWorker{}); err != nil { ... }
//
// # Configuration
//
// Tunables (workers, retries, timeouts, vacuum interval) come from Radish
// environment variables (RADISH_NUM_WORKERS, RADISH_TASK_RETRIES, etc.).
// Endeavor does not define ENDEAVOR_RADISH_* variables. Connection settings are
// always managed through the Endeavor store in production; see
// [config.DaikonConfig.RadishConfig].
//
// # Controller epochs
//
// Periodic controllers that self-reschedule (catalog sync, MCP refresh, beacon
// refresh, and similar) should only have one active controller chain per server
// run. Persisted tasks can outlive a process, so each controller task should
// carry a generation field stamped from [Epoch].
//
// [Start] begins the server-run epoch. Domain Start functions enqueue the first
// controller task with [Epoch]. Successors inherit that generation. Domain
// Shutdown functions call [BumpEpoch] so scheduled successors are rejected on
// delivery. Workers skip tasks when [IsStaleEpoch] reports true on the first
// attempt (retries skip the check so transient schedule failures can recover).
//
// Example:
//
//	// on package Start:
//	gen := daikon.Epoch()
//	daikon.Enqueue(ctx, &MyControllerTask{Generation: gen})
//
//	// on package Shutdown:
//	daikon.BumpEpoch()
//
//	// in the worker:
//	if info.Attempts <= 1 && daikon.IsStaleEpoch(task.Generation) {
//	    return nil
//	}
package daikon

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/radish"
)

var (
	ErrNotInitialized = errors.New("daikon: not initialized")
	ErrStoreRequired  = errors.New("daikon: store is required for non-mock configuration")
)

var (
	mu        sync.RWMutex
	instance  *radish.Radish
	initOnce  sync.Once
	startOnce sync.Once
	initErr   error
	startErr  error
)

// Init constructs the global Radish instance. When store is non-nil, cfg is
// converted to managed mode using store.SQLDB(). When store is nil, cfg must
// be a mock configuration ([config.DaikonConfig.IsMock]).
func Init(cfg config.DaikonConfig, st *store.Store) error {
	initOnce.Do(func() {
		var rcfg radish.Config
		var err error

		switch {
		case st != nil:
			var conn *sql.DB
			if conn, err = st.SQLDB(); err != nil {
				if !cfg.IsMock() {
					initErr = err
					return
				}
				rcfg = cfg.Config
				rcfg.ManagedDB = false
				rcfg.Conn = nil
				if err = rcfg.Validate(); err != nil {
					initErr = err
					return
				}
				break
			}
			if rcfg, err = cfg.RadishConfig(conn); err != nil {
				initErr = err
				return
			}
		case cfg.IsMock():
			rcfg = cfg.Config
			rcfg.ManagedDB = false
			rcfg.Conn = nil
			if err = rcfg.Validate(); err != nil {
				initErr = err
				return
			}
		default:
			initErr = ErrStoreRequired
			return
		}

		var tasks *radish.Radish
		if tasks, err = radish.New(&rcfg); err != nil {
			initErr = err
			return
		}

		mu.Lock()
		instance = tasks
		mu.Unlock()
		resetEpoch()
	})
	return initErr
}

// Register adds a worker to the global Radish instance. Must be called after
// [Init] and before [Start].
func Register[T radish.Task](worker radish.Worker[T]) error {
	r, ok := Get()
	if !ok {
		return ErrNotInitialized
	}
	return radish.Register(r, worker)
}

// Start runs the Radish executor pool.
func Start() error {
	startOnce.Do(func() {
		r, ok := Get()
		if !ok {
			startErr = ErrNotInitialized
			return
		}
		beginEpoch()
		startErr = r.Run()
	})
	return startErr
}

// Shutdown stops executors and clears the singleton so tests can re-init.
func Shutdown() {
	mu.Lock()
	if instance != nil {
		instance.Shutdown()
	}
	instance = nil
	initErr = nil
	startErr = nil
	mu.Unlock()
	initOnce = sync.Once{}
	startOnce = sync.Once{}
	resetEpoch()
}

// Get returns the global Radish instance and whether it is initialized.
func Get() (*radish.Radish, bool) {
	mu.RLock()
	defer mu.RUnlock()
	return instance, instance != nil
}

// Enqueue adds a task for immediate execution.
func Enqueue(ctx context.Context, task radish.Task) (id int64, err error) {
	r, ok := Get()
	if !ok {
		return 0, ErrNotInitialized
	}
	return r.Enqueue(ctx, task)
}

// Schedule adds a task to run no earlier than executeAfter.
func Schedule(ctx context.Context, task radish.Task, executeAfter time.Time) (id int64, err error) {
	r, ok := Get()
	if !ok {
		return 0, ErrNotInitialized
	}
	return r.Schedule(ctx, task, executeAfter)
}

// Cancel marks a scheduled or queued task as cancelled so it will not run.
func Cancel(ctx context.Context, id int64) error {
	r, ok := Get()
	if !ok {
		return ErrNotInitialized
	}
	return r.Cancel(ctx, id)
}
