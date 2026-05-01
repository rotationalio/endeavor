package flask

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"go.opentelemetry.io/otel/attribute"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
)

var ErrRetryCheckExperimentStatus = errors.New("retry check experiment status task")

const (
	MaxRunProcessingTime = 90 * time.Minute
)

// This task checks if the status of an experiment run has changed and if so, updates
// its status and the status of the experiment. If the status is not yet complete, it
// schedules itself to run again after a delay.
type CheckExperimentStatusTask struct {
	RunID      ulid.ULID
	flask      *Flask
	tx         txn.Txn
	tasks      []*models.RunTask
	run        *models.Run
	experiment *models.Experiment
}

// Ensure CheckExperimentStatusTask implements the radish.Task interface.
var _ radish.Task = (*CheckExperimentStatusTask)(nil)

// Execute the check experiment status task.
func (t *CheckExperimentStatusTask) Do(ctx context.Context) (err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.check_experiment_status",
		trace.WithAttributes(teltrace.UlidAttrs("run.id", t.RunID)...))
	defer func() { spanEnd("experiment status check completed", err) }()

	if err = t.Check(ctx); err != nil {
		rlog.ErrorAttrs(ctx, "could not check experiment status",
			slog.Any("err", err),
			slog.String("run_id", t.RunID.String()),
		)
		return ErrRetryCheckExperimentStatus
	}

	// If the run status is not completed, schedule another check in the future,
	// so long as the run hasn't taken longer than MaxRunProcessingTime.
	if t.run.Status < enum.TaskStatusCompleted {
		t.flask.queue.Schedule(time.Now().Add(5*time.Minute), &CheckExperimentStatusTask{
			RunID: t.RunID,
			flask: t.flask,
		}, radish.WithContext(teltrace.DetachContextForAsync(ctx)),
			radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))
		rlog.DebugAttrs(ctx, "scheduled another run/experiment status check", slog.String("run_id", t.run.ID.String()))
	}
	return nil
}

// Check the status of the experiment run and update it and the experiment as needed.
// This is separated from Do() so that it can be called from other tasks, such as
// the GenerationTask when they complete; however this method assumes that the check is
// being run in an external task context and does not manage retries itself.
func (t *CheckExperimentStatusTask) Check(ctx context.Context) (err error) {
	teltrace.AddSpanEvent(ctx, "experiment_status.check_started", teltrace.UlidAttrs("run.id", t.RunID)...)
	rlog.DebugAttrs(ctx, "checking experiment run status", slog.String("run_id", t.RunID.String()))
	if t.tx, err = t.flask.store.Begin(ctx, store.WriteOpts); err != nil {
		return err
	}
	defer t.tx.Rollback()

	if t.run, err = t.tx.RetrieveRun(t.RunID); err != nil {
		return errors.Fmt("could not retrieve run %s: %w", t.RunID, err)
	}

	if t.run.Status >= enum.TaskStatusCompleted {
		// The run is already completed, nothing to do.
		teltrace.AddSpanEvent(ctx, "experiment_status.run_already_complete", teltrace.UlidAttrs("run.id", t.run.ID)...)
		rlog.DebugAttrs(ctx, "run is already completed, nothing to do", slog.String("run_id", t.run.ID.String()))
		return nil
	}

	// Track failures, unique test cases (in case there are multiple generations for the same test case),
	// and the generations we've checked in the first process, to reduce processing later.
	failures := 0
	cases := make(map[ulid.ULID]struct{})

	// Get all of the tasks for the run.
	if t.tasks, err = t.tx.ListRunTasks(t.run.ID); err != nil {
		return errors.Fmt("could not list tasks for run %s: %w", t.run.ID, err)
	}

	// Determine if all the generations for the run are completed.
	for _, task := range t.tasks {
		// If we find at least one generation that is not completed, the run is still active.
		if task.Status < enum.TaskStatusCompleted {
			attrs := slices.Concat(
				teltrace.UlidAttrs("run.id", task.RunID),
				teltrace.UlidAttrs("testcase.id", task.TestCaseID),
				[]attribute.KeyValue{teltrace.EndeavorString("run_task.status", task.Status.String())},
			)
			teltrace.AddSpanEvent(ctx, "experiment_status.run_task_incomplete", attrs...)
			rlog.DebugAttrs(ctx, "run task is not complete",
				slog.String("run_id", task.RunID.String()),
				slog.String("testcase_id", task.TestCaseID.String()),
				slog.String("status", task.Status.String()),
			)
			break
		}

		// Track the test cases we've seen and count failures.
		cases[task.TestCaseID] = struct{}{}
		if task.Status == enum.TaskStatusFailed {
			failures++
		}
	}

	// The run is complete if we have completed/failed/canceled tasks for all test cases
	// The run is failed if all test cases have failed, if at least one succeeded, the run is completed.
	if len(cases) == len(t.tasks) {
		if failures == len(t.tasks) {
			t.run.Status = enum.TaskStatusFailed
		} else {
			t.run.Status = enum.TaskStatusCompleted
		}
	}

	teltrace.AddSpanEvent(ctx, "experiment_status.evaluated",
		teltrace.EndeavorString("run.status", t.run.Status.String()),
		teltrace.EndeavorInt("run.tasks.total", len(t.tasks)),
		teltrace.EndeavorInt("run.tasks.completed_cases", len(cases)),
		teltrace.EndeavorInt("run.tasks.failures", failures),
	)
	rlog.DebugAttrs(ctx, "checked run status",
		slog.String("run_id", t.run.ID.String()),
		slog.String("status", t.run.Status.String()),
		slog.Int("total_test_cases", len(t.tasks)),
		slog.Int("completed_test_cases", len(cases)),
		slog.Int("failed_test_cases", failures),
	)

	// If the run is still not complete and we've reached max processing time,
	// mark the run as canceled including all generations that are not completed.
	if time.Now().After(t.run.Created.Add(MaxRunProcessingTime)) && t.run.Status < enum.TaskStatusCompleted {
		rlog.WarnAttrs(ctx, "run has exceeded maximum processing time, marking as canceled", slog.String("run_id", t.run.ID.String()))
		cancelAttrs := slices.Concat(
			teltrace.UlidAttrs("run.id", t.run.ID),
			[]attribute.KeyValue{teltrace.EndeavorDuration("run.max_processing_time", MaxRunProcessingTime)},
		)
		teltrace.AddSpanEvent(ctx, "experiment_status.canceled_max_processing_time", cancelAttrs...)
		t.run.Status = enum.TaskStatusCanceled

		// Mark all incomplete tasks as canceled.
		for _, task := range t.tasks {
			if task.Status >= enum.TaskStatusCompleted {
				continue
			}

			task.Status = enum.TaskStatusCanceled
			if err = t.tx.UpdateRunTask(task); err != nil {
				return errors.Fmt("could not update run task for run %s and test case %s: %w",
					task.RunID, task.TestCaseID, err)
			}
		}
	}

	// Update the experiment status based on the run status.
	if t.experiment, err = t.tx.RetrieveExperiment(t.run.ExperimentID); err != nil {
		return errors.Fmt("could not retrieve experiment %s: %w", t.run.ExperimentID, err)
	}

	switch t.run.Status {
	case enum.TaskStatusCompleted:
		t.experiment.Status = enum.ExperimentStatusReview
	case enum.TaskStatusFailed, enum.TaskStatusCanceled:
		t.experiment.Status = enum.ExperimentStatusError
	default:
		t.experiment.Status = enum.ExperimentStatusActive
	}

	if err = t.tx.UpdateRun(t.run); err != nil {
		return errors.Fmt("could not update run %s: %w", t.run.ID, err)
	}

	if err = t.tx.UpdateExperiment(t.experiment); err != nil {
		return errors.Fmt("could not update experiment %s: %w", t.experiment.ID, err)
	}

	if err = t.tx.Commit(); err != nil {
		return err
	}

	// Enqueue follow-on tasks for completed runs.
	if t.run.Status == enum.TaskStatusCompleted {
		t.flask.queue.Queue(&AggregateGenerationsTask{
			RunID: t.run.ID,
			flask: t.flask,
		}, radish.WithContext(teltrace.DetachContextForAsync(ctx)),
			radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))

		t.flask.queue.Queue(&MetricsAggregationTask{
			RunID:  t.run.ID,
			TaskID: t.experiment.TaskID,
			flask:  t.flask,
		}, radish.WithContext(teltrace.DetachContextForAsync(ctx)),
			radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))
	}
	return nil
}
