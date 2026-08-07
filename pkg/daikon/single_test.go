package daikon_test

import (
	"context"
	"log/slog"
	"path/filepath"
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

// TestIsSingleInstance covers the lifecycle and awaiting-task branches.
func TestIsSingleInstance(t *testing.T) {
	// Covers the lifecycle guard when Daikon has not been initialized; an
	// uninitialized queue is treated as awaiting so callers do not schedule.
	t.Run("not initialized", func(t *testing.T) {
		daikon.Shutdown()

		ok, err := daikon.IsAwaiting(context.Background(), branchInfo(1))
		require.ErrorIs(t, err, daikon.ErrNotInitialized)
		require.True(t, ok)
	})

	// Covers an initialized queue with no awaiting tasks.
	t.Run("no awaiting tasks", func(t *testing.T) {
		installBranchDaikonWorkers(t, true, 1)

		ok, err := daikon.IsAwaiting(context.Background(), branchInfo(1))
		require.NoError(t, err)
		require.False(t, ok)
	})

	// Covers a matching scheduled task.
	t.Run("one matching scheduled task", func(t *testing.T) {
		installBranchDaikon(t, true)

		id, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(time.Hour))
		require.NoError(t, err)
		require.Positive(t, id)

		ok, err := daikon.IsAwaiting(context.Background(), branchInfo(id))
		require.NoError(t, err)
		require.True(t, ok)
	})

	// Covers multiple awaiting tasks without depending on task identity.
	t.Run("multiple scheduled tasks", func(t *testing.T) {
		installBranchDaikon(t, true)

		firstID, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(time.Hour))
		require.NoError(t, err)
		secondID, err := daikon.Schedule(context.Background(), &branchTask{}, time.Now().Add(2*time.Hour))
		require.NoError(t, err)
		require.Greater(t, secondID, firstID)

		ok, err := daikon.IsAwaiting(context.Background(), branchInfo(firstID))
		require.NoError(t, err)
		require.True(t, ok)
	})
}

// TestScheduleSingleInstance covers scheduling, rejection, and fallback paths.
func TestScheduleSingleInstance(t *testing.T) {
	// Covers validation that task kinds differ; expects ErrTaskKindMismatch.
	t.Run("kind mismatch", func(t *testing.T) {
		daikon.Shutdown()

		id, err := daikon.ScheduleOnlyOne(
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

		followUpID, err := daikon.ScheduleOnlyOne(
			context.Background(),
			branchInfo(id+1),
			&branchTask{},
			time.Now().Add(2*time.Hour),
		)
		require.Zero(t, followUpID)
		require.ErrorIs(t, err, daikon.ErrHighlander)
	})

	// Covers the replacement fallback when checking task state fails; the
	// detached scheduling context still permits the replacement to be created.
	t.Run("falls back to replacement after check error", func(t *testing.T) {
		installBranchDaikon(t, true)

		previousLogger := rlog.Default()
		capture := rlogtesting.NewCapturingTestHandler(nil)
		rlog.SetDefault(rlog.New(slog.New(capture)))
		t.Cleanup(func() { rlog.SetDefault(previousLogger) })

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		id, err := daikon.ScheduleOnlyOne(
			ctx,
			branchInfo(1),
			&branchTask{},
			time.Now().Add(time.Hour),
		)
		require.Positive(t, id)
		require.NoError(t, err)

		var messages []string
		for _, record := range capture.Records() {
			messages = append(messages, record.Message)
		}
		require.Contains(t, messages, "daikon: could not determine if there is a scheduled task of this kind")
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
	// These tests only inspect scheduling state; avoid having executors race
	// those assertions and teardown while SQLite is being reinitialized.
	cfg.PollInterval = 30 * time.Second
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
