package daikon

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/broker/cursor"
	"go.rtnl.ai/x/rlog"

	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

//===============================================
// Single-Instance Helpers API
//===============================================

// IsAwaiting returns true if there are any tasks of the same info.Kind awaiting
// processing (scheduled, pending, or retry). Running and completed tasks are
// ignored. It also returns true when the queue is uninitialized or a listing
// error occurs, so callers fail closed and do not schedule a duplicate.
func IsAwaiting[T radish.Task](ctx context.Context, info *radish.TaskInfo[T]) (_ bool, err error) {
	instanceMu.RLock()
	defer instanceMu.RUnlock()
	if instance == nil {
		return true, ErrNotInitialized
	}

	var tasks *cursor.Cursor
	if tasks, err = instance.List(ctx, cursor.Where().Kinds(info.Kind).Awaiting()); err != nil {
		return true, err
	}
	defer tasks.Close()

	if tasks.Count() != 0 {
		return true, nil
	}
	return false, nil
}

// ScheduleOnlyOne schedules a single-instance task when no task of the same
// kind is already awaiting processing. Running tasks are ignored and may
// continue to completion. It returns an error if task.Kind() and info.Kind do
// not match or if another task is already awaiting processing.
func ScheduleOnlyOne[T radish.Task](ctx context.Context, info *radish.TaskInfo[T], task T, executeAfter time.Time) (id int64, err error) {
	if task.Kind() != info.Kind {
		return 0, ErrTaskKindMismatch
	}

	// Detached context from tracing for scheduling.
	detachedCtx := teltrace.DetachContextForAsync(ctx)

	var awaiting bool
	if awaiting, err = IsAwaiting(ctx, info); !awaiting && err == nil {
		var serr error
		if id, serr = Schedule(detachedCtx, task, executeAfter); serr != nil {
			rlog.ErrorAttrs(ctx, "daikon: could not schedule next refresh for ", slog.Any("err", serr), slog.String("kind", info.Kind))
		}
		return id, nil
	} else if err != nil {
		// If we get an error listing then just do a replace; this locks the task
		// table so it is a fallback only and we log a big warning.
		rlog.WarnAttrs(ctx, "daikon: could not determine if there is a scheduled task of this kind", slog.Any("err", err), slog.String("kind", info.Kind))
		var serr error
		if id, serr = Schedule(detachedCtx, task, executeAfter, radish.OnlyOneReplace()); serr != nil {
			rlog.ErrorAttrs(ctx, "daikon: could not replace scheduled tasks of this kind", slog.Any("err", serr), slog.String("kind", info.Kind))
			return 0, errors.Join(err, serr)
		}
		return id, nil
	}

	// We didn't have a single instance
	rlog.WarnAttrs(ctx, "daikon: there was already a scheduled task of this kind", slog.String("kind", info.Kind))
	return 0, ErrHighlander
}
