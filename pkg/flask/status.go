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
	// so long as the run hasn't taken longer than 24 hours.
	if t.run.Status != enum.TaskStatusCompleted {
		if t.run.Created.Add(24 * time.Hour).After(time.Now()) {
			// If it's been 24 hours since the run has been created then don't schedule
			// another check, the run is likely stuck.
			log.Error().Str("run_id", t.run.ID.String()).Msg("run has been active for more than 24 hours, not scheduling another status check")
			return nil
		}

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
	if t.tx, err = t.flask.store.Begin(true); err != nil {
		return err
	}
	defer t.tx.Rollback()

	if t.run, err = t.tx.GetRun(ctx, t.RunID); err != nil {
		return errors.Fmt("could not retrieve run %s: %w", t.RunID, err)
	}

	if t.experiment, err = t.tx.GetExperiment(ctx, t.run.ExperimentID); err != nil {
		return errors.Fmt("could not retrieve experiment %s: %w", t.run.ExperimentID, err)
	}

	return t.tx.Commit()
}
