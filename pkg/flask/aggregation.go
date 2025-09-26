package flask

import (
	"context"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

var ErrRetryCheckAggregateGenerations = errors.New("retry aggregate generations task")

type AggregateGenerationsTask struct {
	RunID ulid.ULID
	flask *Flask
	tx    txn.Txn
	run   *models.Run
}

// Ensure AggregateGenerationsTask implements the radish.Task interface.
var _ radish.Task = (*AggregateGenerationsTask)(nil)

// Execute the aggregate generations task.
func (t *AggregateGenerationsTask) Do(ctx context.Context) (err error) {
	t.Log().Debug().Msg("aggregating generations for run")
	if t.tx, err = t.flask.store.Begin(true); err != nil {
		return err
	}
	defer t.tx.Rollback()

	if t.run, err = t.tx.GetRun(ctx, t.RunID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Run must have been deleted so do not retry this task anymore.
			return nil
		}

		// Probably a database error so retry the run
		t.Log().Error().Err(err).Msg("could not retrieve run from the database")
		return ErrRetryCheckAggregateGenerations
	}

	// Zero out the statistics fields to ensure correctness
	t.run.InputTokens = 0
	t.run.OutputTokens = 0
	t.run.TotalCost = 0.0
	t.run.EnergyCost = 0.0
	t.run.InferenceLatency = 0
	t.run.TotalGenerations = 0
	t.run.FailedGenerations = 0
	t.run.CanceledGenerations = 0

	// Fetch all generations for the run and aggregate their statistics
	for _, generationID := range t.run.GenerationIDs {
		var generation *models.Generation
		if generation, err = t.tx.GetGeneration(ctx, generationID); err != nil {
			if errors.Is(err, errors.ErrNotFound) {
				// Generation must have been deleted so skip it
				t.Log().Warn().Str("generation_id", generationID.String()).Msg("generation not found, skipping")
				continue
			}

			t.Log().Error().Err(err).Str("generation_id", generationID.String()).Msg("could not retrieve generation from the database")
			return ErrRetryCheckAggregateGenerations
		}

		t.run.TotalGenerations++

		switch generation.Status {
		case enum.TaskStatusFailed:
			t.run.FailedGenerations++
		case enum.TaskStatusCancelled:
			t.run.CanceledGenerations++
		}

		t.run.InputTokens += generation.InputTokens
		t.run.OutputTokens += generation.OutputTokens
		t.run.TotalCost += generation.APICost
		t.run.EnergyCost += generation.EnergyCost
		t.run.InferenceLatency += generation.Latency
	}

	if err = t.tx.UpdateRun(ctx, t.run); err != nil {
		t.Log().Error().Err(err).Msg("could not update run with aggregated generation statistics")
		return ErrRetryCheckAggregateGenerations
	}

	if err = t.tx.Commit(); err != nil {
		t.Log().Error().Err(err).Msg("could not commit transaction")
		return ErrRetryCheckAggregateGenerations
	}

	t.Log().Debug().Msg("completed aggregation of run statistics from generations")
	return nil
}

func (t *AggregateGenerationsTask) Log() *zerolog.Logger {
	logger := log.With().Str("run_id", t.RunID.String()).Logger()
	return &logger
}
