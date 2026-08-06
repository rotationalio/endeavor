package daikon

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/broker/cursor"
	"go.rtnl.ai/radish/models"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/x/rlog"

	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

//===============================================
// Single-Instance Helpers API
//===============================================

// Serializes checking for single instances in IsSingleInstance for the same
// Endeavor instance; for multi-instance Endeavor it cannot guarantee that
// only one instance is running at a time.
var singleInstanceMu sync.Mutex

// Returns true if: 1) there is only one running task for the info.Kind and it's task
// ID matches info.ID, and 2) there are no pending, scheduled, or retrying tasks with
// the same info.Kind.
//
// This is a helper for tasks that are meant to be single-instance for all endeavor
// instances running against the same daikon task table, such as a refresh controller.
// Returns true if it is safe for that single-instance to re-queue it's follow-on
// task within itself.
//
// NOTE: If an error is returned, it may be safer to re-queue with the
// radish.OnlyOneReplace option to ensure that only a single task is enqueued,
// however that option will lock the tasks table, so it is not preferred.
//
// IMPORTANT: for multi-instance Endeavor, this function could race between instances,
// so true may be returned for more than one Endeavor instance in this case. For single
// instances of Endeavor, calls to this function are serialized.
func IsSingleInstance[T radish.Task](ctx context.Context, info *radish.TaskInfo[T]) (_ bool, err error) {
	instanceMu.RLock()
	defer instanceMu.RUnlock()
	if instance == nil {
		return false, ErrNotInitialized
	}

	singleInstanceMu.Lock()
	defer singleInstanceMu.Unlock()

	schedStatuses := []status.Status{status.Pending, status.Scheduled, status.Retry}
	notSingleStatuses := slices.Concat([]status.Status{status.Running}, schedStatuses)
	f := cursor.Where().Kinds(info.Kind).States(notSingleStatuses...)

	var tasks *cursor.Cursor
	if tasks, err = instance.List(ctx, f); err != nil {
		return false, err
	}
	defer tasks.Close()

	switch tasks.Count() {
	case 0:
		return true, nil
	case 1:
		if !tasks.Next() {
			return false, tasks.Err()
		}
		t, err := tasks.Task()
		// No running tasks allowed other than this task and no scheduled tasks
		return t != nil && t.Status == status.Running && t.ID == info.ID, err
	default:
	}

	for tasks.Next() {
		var t *models.TaskMeta
		if t, err = tasks.Task(); err != nil {
			return false, err
		}

		switch {
		case t.Status == status.Running:
			if t.ID != info.ID {
				return false, nil
			}
		case slices.Contains(schedStatuses, t.Status):
			return false, nil
		}
	}

	return true, nil
}

// Schedules a task that is meant to be single-instance from another task of the
// same kind that is currently running. Does not schedule the task if there is
// another running task with a different ID than info.ID or if there is already
// a pending, scheduled, or retrying task with the same kind.
//
// Will return an error if the task.Kind() and info.Kind are not equal or if
// there is another instance already running or scheduled.
//
// IMPORTANT: for multi-instance Endeavor, this function could race between instances,
// so more than one of the same task may be scheduled. For single instances of
// Endeavor, calls to this function are serialized.
func ScheduleSingleInstance[T radish.Task](ctx context.Context, info *radish.TaskInfo[T], task T, executeAfter time.Time) (id int64, err error) {
	if task.Kind() != info.Kind {
		return 0, ErrTaskKindMismatch
	}

	// Detached context from tracing for scheduling.
	detachedCtx := teltrace.DetachContextForAsync(ctx)

	// NOTE: IsSingleInstance serializes calls to itself within the same Endeavor
	// instance, but not for multi-instance Endeavor.
	var single bool
	if single, err = IsSingleInstance(ctx, info); single && err == nil {
		var serr error
		if id, serr = Schedule(detachedCtx, task, executeAfter); serr != nil {
			rlog.ErrorAttrs(ctx, "daikon: could not schedule next refresh for single instance", slog.Any("err", serr))
		}
		return id, nil
	} else if err != nil {
		// If we get an error trying to find out if it's a single instance, then
		// fallback to replacing the task; this will cause a task table lock but
		// it's the safest way to ensure we queue a task.
		rlog.ErrorAttrs(ctx, "daikon: could not determine single instance", slog.Any("err", err))
		var serr error
		if id, serr = Schedule(detachedCtx, task, executeAfter, radish.OnlyOneReplace()); serr != nil {
			rlog.ErrorAttrs(ctx, "daikon: could not replace next scheduled instance", slog.Any("err", serr))
			return 0, errors.Join(err, serr)
		}
		return id, nil
	}

	// We didn't have a single instance
	rlog.WarnAttrs(ctx, "daikon: there was already a scheduled single instance", slog.Any("task", task))
	return 0, ErrHighlander
}
