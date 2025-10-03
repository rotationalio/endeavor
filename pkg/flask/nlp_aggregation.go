package flask

import (
	"context"
	"database/sql"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/stats"
)

var ErrRetryNLPMetricsRunAggregation = errors.New("retry nlp metrics run aggregation task")

// Aggregates NLP metrics on the [models.Generation]s for a [models.Run].
type NLPRunMetricsAggregationTask struct {
	RunID ulid.ULID
	flask *Flask
	tx    txn.Txn
	run   *models.Run
}

// Ensure NLPMetricsRunAggregationTask implements the [radish.Task] interface.
var _ radish.Task = (*NLPRunMetricsAggregationTask)(nil)

// Runs NLP metrics for a [models.Generation].
func (t *NLPRunMetricsAggregationTask) Do(ctx context.Context) (err error) {
	t.Log().Debug().Msg("running nlp metrics aggregation for run")

	// Initialize txn
	if t.tx, err = t.flask.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		return err
	}
	defer t.tx.Rollback()

	// Get the run
	if t.run, err = t.tx.RetrieveRun(t.RunID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Run must have been deleted so do not retry this task anymore
			return nil
		}

		// Probably a database error so retry the run
		t.Log().Error().Err(err).Msg("could not retrieve run from the database")
		return ErrRetryNLPMetricsRunAggregation
	}

	// Fetch all generations for the run and aggregate their NLP metrics
	// TODO: handle pagination if there are many generations
	var tasks []*models.RunTask
	if tasks, err = t.tx.ListRunTasks(t.run.ID); err != nil {
		t.Log().Error().Err(err).Msg("could not list run tasks for run")
		return ErrRetryCheckAggregateGenerations
	}

	metrics := make(map[string]*models.Metric, 0)
	for _, task := range tasks {
		if task.GenerationID.IsZero() {
			if task.Status == enum.TaskStatusCompleted {
				// There should have been a generation created for this task
				t.Log().Error().
					Str("test_case_id", task.TestCaseID.String()).
					Msg("run task marked completed but no generation found")
			}

			// No generation was created for this task yet, so continue
			continue
		}

		var generation *models.Generation
		if generation, err = t.tx.RetrieveGeneration(task.GenerationID); err != nil {
			if errors.Is(err, errors.ErrNotFound) {
				// Generation must have been deleted so skip it
				t.Log().Warn().Str("generation_id", task.GenerationID.String()).Msg("generation not found, skipping")
				continue
			}

			t.Log().Error().Err(err).Str("generation_id", task.GenerationID.String()).Msg("could not retrieve generation from the database")
			return ErrRetryNLPMetricsRunAggregation
		}

		// For each metric on the generation, aggregate it on the run
		for genMetricID, score := range generation.Scores {
			// Load the generation metric
			var genMetric *models.Metric
			if genMetric, err = t.tx.RetrieveMetric(genMetricID); err != nil {
				if errors.Is(err, errors.ErrNotFound) {
					// Metric must have been deleted so skip it
					t.Log().Warn().Str("generation_id", generation.ID.String()).Str("metric_id", genMetricID.String()).Msg("metric from generation scores not found, skipping")
					continue
				}

				return err
			}

			// Get or create the associated run metric
			var (
				runMetric *models.Metric
				ok        bool
			)
			if runMetric, ok = metrics[genMetric.Name]; !ok {
				runMetric = &models.Metric{
					Criterion: models.Criterion{
						Name:        genMetric.Name,
						Description: genMetric.Description,
						Type:        enum.MetricTypeComputed,
					},
					TaskID: t.RunID,
				}

				if err = t.tx.CreateMetric(runMetric); err != nil {
					return err
				}
			}

			// Get or create the associated stats scores on the run
			var scores stats.Statistics[float64]
			if scores, ok := t.run.Scores[runMetric.ID]; !ok {
				// Create statistics for the metric
				scores = *new(stats.Statistics[float64])
				t.run.Scores[runMetric.ID] = scores
			}

			// Update the score aggregation
			scores.Update(score)
		}
	}

	// Store the updated run
	if err = t.tx.UpdateRun(t.run); err != nil {
		t.Log().Error().Err(err).Msg("could not update run with aggregated nlp metrics")
		return ErrRetryNLPMetricsRunAggregation
	}

	if err = t.tx.Commit(); err != nil {
		t.Log().Error().Err(err).Msg("could not commit transaction")
		return ErrRetryNLPMetricsRunAggregation
	}

	t.Log().Debug().Msg("completed nlp metrics aggregation for run")
	return nil
}

// ############################################################################
// Helpers
// ############################################################################

// Logging helper
func (t *NLPRunMetricsAggregationTask) Log() *zerolog.Logger {
	logger := log.With().Str("run_id", t.RunID.String()).Logger()
	return &logger
}
