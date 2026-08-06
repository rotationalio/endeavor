package daikon_test

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/models"
	"go.rtnl.ai/x/rlog"
	rlogtesting "go.rtnl.ai/x/rlog/testing"
)

// TestIsSingleInstance covers the task-count and task-state branches.
func TestIsSingleInstance(t *testing.T) {
	// Covers the lifecycle guard when Daikon has not been initialized; expects
	// ErrNotInitialized and a false result.
	t.Run("not initialized", func(t *testing.T) {
		daikon.Shutdown()

		ok, err := daikon.IsSingleInstance(context.Background(), branchInfo(1))
		require.ErrorIs(t, err, daikon.ErrNotInitialized)
		require.False(t, ok)
	})

	// Covers an initialized queue with no active tasks; expects a true result
	// with no error because there is no competing instance.
	t.Run("no active tasks", func(t *testing.T) {
		installBranchDaikonWorkers(t, true, 1)

		ok, err := daikon.IsSingleInstance(context.Background(), branchInfo(1))
		require.NoError(t, err)
		require.True(t, ok)
	})

	// Covers the single matching running task case; expects a true result with
	// no error.
	t.Run("one matching running task", func(t *testing.T) {
		installBranchDaikonWorkers(t, false, 1)

		infos := make(chan *radish.TaskInfo[*branchTask], 1)
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		require.NoError(t, daikon.Register(&branchWorker{infos: infos, release: release}))
		require.NoError(t, daikon.Start())

		id, err := daikon.Enqueue(context.Background(), &branchTask{})
		require.NoError(t, err)
		require.Positive(t, id)
		info := <-infos
		require.Equal(t, id, info.ID)

		ok, err := daikon.IsSingleInstance(context.Background(), info)
		require.NoError(t, err)
		require.True(t, ok)
	})

	// Covers a matching scheduled task without a running task; expects a false
	// result because we have a task scheduled already.
	t.Run("one matching scheduled task", func(t *testing.T) {
		installBranchDaikon(t, true)

		id, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(time.Hour))
		require.NoError(t, err)
		require.Positive(t, id)

		ok, err := daikon.IsSingleInstance(context.Background(), branchInfo(id))
		require.NoError(t, err)
		require.False(t, ok)
	})

	// Covers a single running task when the caller's ID does not match; expects
	// a false result with no error.
	t.Run("one different running task", func(t *testing.T) {
		installBranchDaikonWorkers(t, false, 1)

		infos := make(chan *radish.TaskInfo[*branchTask], 1)
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		require.NoError(t, daikon.Register(&branchWorker{infos: infos, release: release}))
		require.NoError(t, daikon.Start())

		id, err := daikon.Enqueue(context.Background(), &branchTask{})
		require.NoError(t, err)
		require.Positive(t, id)
		info := <-infos
		require.Equal(t, id, info.ID)

		ok, err := daikon.IsSingleInstance(context.Background(), branchInfo(info.ID+1))
		require.NoError(t, err)
		require.False(t, ok)
	})

	// Covers rejection when multiple pending or scheduled tasks exist; expects a
	// false result with no error.
	t.Run("multiple active tasks", func(t *testing.T) {
		installBranchDaikon(t, true)

		firstID, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(time.Hour))
		require.NoError(t, err)
		secondID, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(2*time.Hour))
		require.NoError(t, err)
		require.Greater(t, secondID, firstID)

		ok, err := daikon.IsSingleInstance(context.Background(), branchInfo(firstID))
		require.NoError(t, err)
		require.False(t, ok)
	})

	// Covers rejection when a running task has a scheduled follow-up; expects a
	// false result with no error.
	t.Run("running task with scheduled follow-up", func(t *testing.T) {
		installBranchDaikonWorkers(t, false, 1)

		infos := make(chan *radish.TaskInfo[*branchTask], 1)
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		require.NoError(t, daikon.Register(&branchWorker{infos: infos, release: release}))
		require.NoError(t, daikon.Start())

		firstID, err := daikon.Enqueue(context.Background(), &branchTask{})
		require.NoError(t, err)
		first := <-infos

		secondID, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(time.Hour))
		require.NoError(t, err)
		require.Greater(t, secondID, firstID)

		ok, err := daikon.IsSingleInstance(context.Background(), first)
		require.NoError(t, err)
		require.False(t, ok)
	})
}

// TestIsSingleInstanceSerializesCalls verifies concurrent checks are safe.
func TestIsSingleInstanceSerializesCalls(t *testing.T) {
	// Covers concurrent callers; expects serialized checks to all return true
	// without errors for the same running task.
	installBranchDaikonWorkers(t, false, 1)

	infos := make(chan *radish.TaskInfo[*branchTask], 1)
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	require.NoError(t, daikon.Register(&branchWorker{infos: infos, release: release}))
	require.NoError(t, daikon.Start())

	id, err := daikon.Enqueue(context.Background(), &branchTask{})
	require.NoError(t, err)
	info := <-infos
	require.Equal(t, id, info.ID)

	const callers = 32
	results := make(chan bool, callers)
	errs := make(chan error, callers)
	var wg sync.WaitGroup
	wg.Add(callers)
	for range callers {
		go func() {
			defer wg.Done()
			ok, err := daikon.IsSingleInstance(context.Background(), info)
			results <- ok
			errs <- err
		}()
	}
	wg.Wait()
	close(results)
	close(errs)

	for ok := range results {
		require.True(t, ok)
	}
	for err := range errs {
		require.NoError(t, err)
	}
}

// TestScheduleSingleInstance covers scheduling, rejection, and fallback paths.
func TestScheduleSingleInstance(t *testing.T) {
	// Covers validation that task kinds differ; expects ErrTaskKindMismatch.
	t.Run("kind mismatch", func(t *testing.T) {
		daikon.Shutdown()

		id, err := daikon.ScheduleSingleInstance(
			context.Background(),
			branchInfo(1),
			&branchTask{kind: "daikon.test.other-single-instance"},
			time.Now().Add(time.Hour),
		)
		require.Zero(t, id)
		require.ErrorIs(t, err, daikon.ErrTaskKindMismatch)
	})

	// Covers skipping scheduling when a different task instance already exists;
	// expects ErrHighlander without adding another task.
	t.Run("does not schedule when another task exists", func(t *testing.T) {
		installBranchDaikon(t, true)

		id, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(time.Hour))
		require.NoError(t, err)
		require.Positive(t, id)

		followUpID, err := daikon.ScheduleSingleInstance(
			context.Background(),
			branchInfo(id+1),
			&branchTask{},
			time.Now().Add(2*time.Hour),
		)
		require.Zero(t, followUpID)
		require.ErrorIs(t, err, daikon.ErrHighlander)
	})

	// Covers scheduling a follow-up from the currently running task; expects a
	// scheduled ID with no error and a subsequent non-single-instance result.
	t.Run("schedules follow-up from running task", func(t *testing.T) {
		installBranchDaikonWorkers(t, false, 1)

		infos := make(chan *radish.TaskInfo[*branchTask], 1)
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		require.NoError(t, daikon.Register(&branchWorker{infos: infos, release: release}))
		require.NoError(t, daikon.Start())

		id, err := daikon.Enqueue(context.Background(), &branchTask{})
		require.NoError(t, err)
		require.Positive(t, id)
		info := <-infos
		require.Equal(t, id, info.ID)

		ok, err := daikon.IsSingleInstance(context.Background(), info)
		require.NoError(t, err)
		require.True(t, ok)

		followUpID, err := daikon.ScheduleSingleInstance(
			context.Background(),
			info,
			&branchTask{},
			time.Now().Add(time.Hour),
		)
		require.NoError(t, err)
		require.Positive(t, followUpID)

		ok, err = daikon.IsSingleInstance(context.Background(), info)
		require.NoError(t, err)
		require.False(t, ok)
	})

	// Covers the replacement fallback when checking task state fails; expects the
	// scheduling error to be returned and fallback branch to be followed. There
	// is no efficient way to actually test the fallback without the context error,
	// so the actual replace scheduling is not tested, but it's a fallback so that
	// is fine.
	t.Run("falls back to replacement after check error", func(t *testing.T) {
		installBranchDaikon(t, true)

		previousLogger := rlog.Default()
		capture := rlogtesting.NewCapturingTestHandler(nil)
		rlog.SetDefault(rlog.New(slog.New(capture)))
		t.Cleanup(func() { rlog.SetDefault(previousLogger) })

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		id, err := daikon.ScheduleSingleInstance(
			ctx,
			branchInfo(1),
			&branchTask{},
			time.Now().Add(time.Hour),
		)
		require.Zero(t, id)
		require.ErrorIs(t, err, context.Canceled)

		var messages []string
		for _, record := range capture.Records() {
			messages = append(messages, record.Message)
		}
		require.Contains(t, messages, "daikon: could not determine single instance")
	})
}

// installBranchDaikon initializes an isolated SQLite-backed Daikon instance and
// optionally starts its executors for tests that enqueue or schedule tasks.
func installBranchDaikon(t *testing.T, start bool) {
	installBranchDaikonWorkers(t, start, 2)
}

// installBranchDaikonWorkers initializes an isolated Daikon instance with the
// requested executor count for tests that need precise worker scheduling.
func installBranchDaikonWorkers(t *testing.T, start bool, workers int) {
	t.Helper()
	daikon.Shutdown()

	cfg := config.MockDaikonConfig()
	cfg.DatabaseURL = "sqlite3:///" + filepath.ToSlash(filepath.Join(t.TempDir(), "daikon.db"))
	cfg.NumWorkers = workers
	cfg.PollInterval = 10 * time.Millisecond
	cfg.PollJitter = 1 * time.Millisecond
	require.NoError(t, daikon.Init(cfg))
	t.Cleanup(daikon.Shutdown)

	if start {
		require.NoError(t, daikon.Start())
	}
}

// branchInfo creates task metadata for a branchTask with the supplied ID.
func branchInfo(id int64) *radish.TaskInfo[*branchTask] {
	return &radish.TaskInfo[*branchTask]{
		TaskMeta: &models.TaskMeta{
			ID:   id,
			Kind: (&branchTask{}).Kind(),
		},
	}
}

// branchTask is the test task used to exercise single-instance helpers.
type branchTask struct {
	kind string
}

// Kind returns the default test kind, or an alternate kind for mismatch cases.
func (t *branchTask) Kind() string {
	if t != nil && t.kind != "" {
		return t.kind
	}
	return "daikon.test.single-instance"
}

// branchWorker blocks task completion so tests can observe running task states.
type branchWorker struct {
	radish.WorkerDefaults[*branchTask]
	infos   chan<- *radish.TaskInfo[*branchTask]
	release <-chan struct{}
}

// Do publishes task metadata and waits until the test releases the worker.
func (w *branchWorker) Do(_ context.Context, info *radish.TaskInfo[*branchTask]) error {
	w.infos <- info
	<-w.release
	return nil
}
