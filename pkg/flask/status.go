package flask

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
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
	run        *models.Run
	experiment *models.Experiment
}

// Ensure CheckExperimentStatusTask implements the radish.Task interface.
var _ radish.Task = (*CheckExperimentStatusTask)(nil)

// Execute the check experiment status task.
func (t *CheckExperimentStatusTask) Do(ctx context.Context) (err error) {
	if err = t.Check(ctx); err != nil {
		log.Error().Err(err).Str("run_id", t.RunID.String()).Msg("could not check experiment status")
		return ErrRetryCheckExperimentStatus
	}

	// If the run status is not completed, schedule another check in the future,
	// so long as the run hasn't taken longer than MaxRunProcessingTime.
	if t.run.Status < enum.TaskStatusCompleted {
		t.flask.queue.Schedule(time.Now().Add(5*time.Minute), &CheckExperimentStatusTask{
			RunID: t.RunID,
			flask: t.flask,
		}, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))
		log.Debug().Str("run_id", t.run.ID.String()).Msg("scheduled another run/experiment status check")
	}
	return nil
}

// Check the status of the experiment run and update it and the experiment as needed.
// This is separated from Do() so that it can be called from other tasks, such as
// the GenerationTask when they complete; however this method assumes that the check is
// being run in an external task context and does not manage retries itself.
func (t *CheckExperimentStatusTask) Check(ctx context.Context) (err error) {
	log.Debug().Str("run_id", t.RunID.String()).Msg("checking experiment run status")
	if t.tx, err = t.flask.store.Begin(true); err != nil {
		return err
	}
	defer t.tx.Rollback()

	if t.run, err = t.tx.GetRun(ctx, t.RunID); err != nil {
		return errors.Fmt("could not retrieve run %s: %w", t.RunID, err)
	}

	if t.run.Status >= enum.TaskStatusCompleted {
		// The run is already completed, nothing to do.
		log.Debug().Str("run_id", t.run.ID.String()).Msg("run is already completed, nothing to do")
		return nil
	}

	// Track failures, unique test cases (in case there are multiple generations for the same test case),
	// and the generations we've checked in the first process, to reduce processing later.
	failures := 0
	cases := make(map[ulid.ULID]struct{})
	checked := make(map[ulid.ULID]struct{})

	// Determine if all the generations for the run are completed.
	for _, generationID := range t.run.GenerationIDs {
		var generation *models.Generation
		if generation, err = t.tx.GetGeneration(ctx, generationID); err != nil {
			return errors.Fmt("could not retrieve generation %s: %w", generationID, err)
		}

		// If we find at least one generation that is not completed, the run is still active.
		if generation.Status < enum.TaskStatusCompleted {
			log.Debug().
				Str("generation_id", generation.ID.String()).
				Str("status", generation.Status.String()).
				Msg("generation is not complete")
			break
		}

		// Track the test cases we've seen and count failures.
		cases[generation.TestCaseID] = struct{}{}
		checked[generation.ID] = struct{}{}
		if generation.Status == enum.TaskStatusFailed {
			failures++
		}
	}

	// The run is complete if we have completed/failed/canceled generations for all test cases
	// The run is failed if all test cases have failed, if at least one succeeded, the run is completed.
	if len(cases) == len(t.run.TestCaseIDs) {
		if failures == len(t.run.TestCaseIDs) {
			t.run.Status = enum.TaskStatusFailed
		} else {
			t.run.Status = enum.TaskStatusCompleted
		}
	}

	log.Debug().
		Str("run_id", t.run.ID.String()).
		Str("status", t.run.Status.String()).
		Int("total_test_cases", len(t.run.TestCaseIDs)).
		Int("total_generation_ids", len(t.run.GenerationIDs)).
		Int("completed_test_cases", len(cases)).
		Int("failed_test_cases", failures).
		Msg("checked run status")

	// If the run is still not complete and we've reached max processing time,
	// mark the run as canceled including all generations that are not completed.
	if time.Now().After(t.run.Created.Add(MaxRunProcessingTime)) && t.run.Status < enum.TaskStatusCompleted {
		log.Warn().Str("run_id", t.run.ID.String()).Msg("run has exceeded maximum processing time, marking as cancelled")
		t.run.Status = enum.TaskStatusCancelled

		// Mark all incomplete generations as canceled.
		for _, generationID := range t.run.GenerationIDs {
			// Skip any generations we've already seen; if we've seen it, it's either completed or failed.
			if _, ok := checked[generationID]; ok {
				continue
			}

			var generation *models.Generation
			if generation, err = t.tx.GetGeneration(ctx, generationID); err != nil {
				return errors.Fmt("could not retrieve generation %s: %w", generationID, err)
			}

			// If the generation is not yet completed, mark it as canceled.
			if generation.Status < enum.TaskStatusCompleted {
				generation.Status = enum.TaskStatusCancelled
				if err = t.tx.UpdateGeneration(ctx, generation); err != nil {
					return errors.Fmt("could not update generation %s: %w", generation.ID, err)
				}
			}
		}
	}

	// Update the experiment status based on the run status.
	if t.experiment, err = t.tx.GetExperiment(ctx, t.run.ExperimentID); err != nil {
		return errors.Fmt("could not retrieve experiment %s: %w", t.run.ExperimentID, err)
	}

	switch t.run.Status {
	case enum.TaskStatusCompleted:
		t.experiment.Status = enum.ExperimentStatusReview
	case enum.TaskStatusFailed, enum.TaskStatusCancelled:
		t.experiment.Status = enum.ExperimentStatusError
	default:
		t.experiment.Status = enum.ExperimentStatusActive
	}

	if err = t.tx.UpdateRun(ctx, t.run); err != nil {
		return errors.Fmt("could not update run %s: %w", t.run.ID, err)
	}

	if err = t.tx.UpdateExperiment(ctx, t.experiment); err != nil {
		return errors.Fmt("could not update experiment %s: %w", t.experiment.ID, err)
	}

	if err = t.tx.Commit(); err != nil {
		return err
	}

	// Enqueue follow-on tasks for completed runs.
	// TODO: @ChrisOkuda -- this is where we'd enqueue a task to compute NLP metrics.
	if t.run.Status == enum.TaskStatusCompleted {
		t.flask.queue.Queue(&AggregateGenerationsTask{
			RunID: t.run.ID,
			flask: t.flask,
		}, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))

		t.flask.queue.Queue(&NLPMetricsTask{
			RunID: t.run.ID,
			flask: t.flask,
		}, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))
	}
	return nil
}
