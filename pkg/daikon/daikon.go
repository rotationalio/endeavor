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
//  2. Set [config.DaikonConfig.ManagedDB] and [radish.Config.Conn] from the store, then [Init].
//  3. Domain packages call [Register] from their Initialize hooks.
//  4. [Start] runs the Radish executor pool (call once before enqueueing work).
//  5. [Shutdown] stops executors and resets state for tests.
//
// Example in server startup:
//
//	conf, err := config.LoadDaikonConfig()
//	daikonCfg := conf
//	daikonCfg.ManagedDB = true
//	daikonCfg.Conn, err = store.SQLDB()
//	if err := daikon.Init(daikonCfg); err != nil { ... }
//	mcp.Initialize(store) // registers worker
//	beacon.Initialize(reloadRoutes) // registers worker
//	// later in Serve:
//	if err := daikon.Start(); err != nil { ... } // no more workers can be registered
//	// later in Shutdown:
//	if err := daikon.Shutdown(); err != nil { ... }
//
// # Tests
//
// Use [config.MockDaikonConfig] for tests (in-memory sqlite broker). The conftest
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
// always managed through the Endeavor store in production by setting ManagedDB and
// Conn on the config before [Init].
//
// # Single-instance tasks
//
// Use [IsSingleInstance] and [ScheduleSingleInstance] for tasks that should have
// at most one active or scheduled instance for a given task kind. A running task
// can pass its [radish.TaskInfo] to [IsSingleInstance] to determine whether it is
// the only running task of that kind and whether another task of the same kind is
// pending, scheduled, or retrying. If it is safe to queue a follow-on task,
// [ScheduleSingleInstance] checks the same conditions and schedules it for the
// requested time:
//
//	func (w *RefreshWorker) Do(ctx context.Context, info *radish.TaskInfo[*RefreshTask]) error {
//		if _, err := daikon.ScheduleSingleInstance(ctx, info, &RefreshTask{}, time.Now()); err != nil {
//			return err
//		}
//		return nil
//	}
//
// These helpers serialize checks only within a single Endeavor process. When
// multiple Endeavor instances share a task table, a race can still allow more
// than one task to be scheduled. If checking the current state fails,
// [ScheduleSingleInstance] falls back to [radish.OnlyOneReplace], which is safer
// but locks the tasks table. [ErrHighlander] is returned when another instance is
// already running or scheduled.
package daikon

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/radish"
)

var (
	ErrAlreadyInitialized = errors.New("daikon: already initialized")
	ErrAlreadyStarted     = errors.New("daikon: already started")
	ErrNotInitialized     = errors.New("daikon: not initialized")
	ErrNotSingleInstance  = errors.New("daikon: not a single instance")
	ErrNotStarted         = errors.New("daikon: not started")
	ErrTaskKindMismatch   = errors.New("daikon: input task kinds do not match")

	// Same as ErrNotSingleInstance, but for fun!
	ErrHighlander = ErrNotSingleInstance
)

var (
	instanceMu sync.RWMutex   // Protects instance
	instance   *radish.Radish // Global radish instance
	started    bool           // true if daikon is started
)

//===============================================
// Lifecycle
//===============================================

// Init constructs the global Radish instance from cfg. When cfg.ManagedDB is true,
// cfg.Conn must already be set by the caller. Takes an exclusive lock on the
// radish instance.
func Init(cfg config.DaikonConfig) error {
	instanceMu.Lock()
	defer instanceMu.Unlock()

	if instance != nil {
		return ErrAlreadyInitialized
	}

	rcfg := cfg.Config
	if rcfg.ManagedDB && rcfg.Conn == nil {
		return radish.ErrNoDatabase
	}

	if err := rcfg.Validate(); err != nil {
		return err
	}

	tasks, err := radish.New(&rcfg)
	if err != nil {
		return err
	}

	instance = tasks
	return nil
}

// Start runs the Radish executor pool. Takes an exclusive lock on the radish
// instance.
func Start() error {
	instanceMu.Lock()
	defer instanceMu.Unlock()

	if instance == nil {
		return ErrNotInitialized
	}
	if started {
		return ErrAlreadyStarted
	}

	if err := instance.Run(); err != nil {
		return err
	}

	started = true
	return nil
}

// Shutdown stops executors and clears the singleton so tests can re-init. Takes
// an exclusive lock on the radish instance.
func Shutdown() {
	instanceMu.Lock()
	defer instanceMu.Unlock()

	if instance != nil {
		instance.Shutdown()
	}

	instance = nil
	started = false
}

//===============================================
// Public API
//===============================================

// Register adds a worker to the global Radish instance. Must be called after
// [Init] and before [Start]. Takes a read lock on the radish instance.
func Register[T radish.Task](worker radish.Worker[T]) error {
	instanceMu.RLock()
	defer instanceMu.RUnlock()
	if instance == nil {
		return ErrNotInitialized
	}
	if started {
		return radish.ErrRunning
	}
	return radish.Register(instance, worker)
}

// Enqueue adds a task for immediate execution. Takes a read lock on the
// radish instance.
func Enqueue(ctx context.Context, task radish.Task, opts ...radish.Option) (id int64, err error) {
	instanceMu.RLock()
	defer instanceMu.RUnlock()
	if instance == nil {
		return 0, ErrNotInitialized
	}
	if !started {
		return 0, ErrNotStarted
	}
	return instance.Enqueue(ctx, task, opts...)
}

// Schedule adds a task to run no earlier than executeAfter. Takes a read lock
// on the radish instance.
func Schedule(ctx context.Context, task radish.Task, executeAfter time.Time, opts ...radish.Option) (id int64, err error) {
	instanceMu.RLock()
	defer instanceMu.RUnlock()
	if instance == nil {
		return 0, ErrNotInitialized
	}
	if !started {
		return 0, ErrNotStarted
	}
	return instance.Schedule(ctx, task, executeAfter, opts...)
}

// Cancel marks a scheduled or queued task as cancelled so it will not run. Takes
// a read lock on the radish instance.
func Cancel(ctx context.Context, id int64) error {
	instanceMu.RLock()
	defer instanceMu.RUnlock()
	if instance == nil {
		return ErrNotInitialized
	}
	if !started {
		return ErrNotStarted
	}
	return instance.Cancel(ctx, id)
}
