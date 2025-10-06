package flask

import (
	"context"
	"database/sql"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/stats"
)

var ErrRetryMetricsAggregation = errors.New("retry metrics aggregation task")

// Aggregates metrics for a [models.Run] from its [models.Generation]s.
type MetricsAggregationTask struct {
	RunID  ulid.ULID
	TaskID ulid.ULID
	flask  *Flask
	tx     txn.Txn
	run    *models.Run
}

// Ensure MetricsAggregationTask implements the [radish.Task] interface.
var _ radish.Task = (*MetricsAggregationTask)(nil)

// Aggregates metrics for a [models.Run]. This method is idempotent and can be re-run.
func (t *MetricsAggregationTask) Do(ctx context.Context) (err error) {
	t.Log().Debug().Msg("computing metrics aggregations")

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
		return ErrRetryMetricsAggregation
	}

	// Load the metrics for the TaskID
	var metrics *models.MetricPage
	if metrics, err = t.tx.ListMetrics(t.TaskID, &models.ULIDCursor{}); err != nil {
		t.Log().Error().Str("task_id", t.TaskID.String()).Err(err).Msg("could not list metrics for task")
		return ErrRetryMetricsAggregation
	}

	// Ensure there is a Scores map
	if t.run.Scores == nil {
		t.run.Scores = make(models.StatsScores[float64], len(metrics.Metrics))
	}

	// Create new stats for each metric, which clears previous values
	metricNames := make(map[ulid.ULID]string)
	for _, metric := range metrics.Metrics {
		t.run.Scores[metric.ID] = new(stats.Statistics[float64])
		metricNames[metric.ID] = metric.Name
	}

	// Fetch all generations for the run
	// TODO: handle pagination if there are many generations
	var tasks []*models.RunTask
	if tasks, err = t.tx.ListRunTasks(t.run.ID); err != nil {
		t.Log().Error().Err(err).Msg("could not list run tasks for run")
		return ErrRetryMetricsAggregation
	}

	// Aggregate the metrics for each generation
	for _, task := range tasks {
		if !task.GenerationID.Valid {
			// There should have been a generation created for this task
			t.Log().Error().
				Str("test_case_id", task.TestCaseID.String()).
				Msg("run task marked completed but no generation found")

			// No generation was created for this task yet, so continue
			continue
		}

		var generation *models.Generation
		if generation, err = t.tx.RetrieveGeneration(task.GenerationID.ULID); err != nil {
			if errors.Is(err, errors.ErrNotFound) {
				// Generation must have been deleted so skip it
				t.Log().Warn().Str("generation_id", task.GenerationID.ULID.String()).Msg("generation not found, skipping")
				continue
			}

			t.Log().Error().Err(err).Str("generation_id", task.GenerationID.ULID.String()).Msg("could not retrieve generation from the database")
			return ErrRetryMetricsAggregation
		}

		// For each metric on the generation, aggregate it on the run
		for metricID, score := range generation.Scores {
			// Get or create the associated stats statsScores on the run
			var (
				statsScores *stats.Statistics[float64]
				ok          bool
			)
			if statsScores, ok = t.run.Scores[metricID]; !ok {
				// Create statistics for the metric
				statsScores = new(stats.Statistics[float64])
				t.run.Scores[metricID] = statsScores
			}

			// Update the score aggregation
			statsScores.Update(score)
		}
	}

	// Debug logging for each metric's completed aggregation
	for metricID, statsScores := range t.run.Scores {
		t.Log().Debug().Str("metric_id", metricID.String()).Str("scores", statsScores.String()).Msgf("finished aggregating scores for metric '%s", metricNames[metricID])
	}

	// Store the updated run
	if err = t.tx.UpdateRun(t.run); err != nil {
		t.Log().Error().Err(err).Msg("could not update run with metrics aggregations")
		return ErrRetryMetricsAggregation
	}

	if err = t.tx.Commit(); err != nil {
		t.Log().Error().Err(err).Msg("could not commit transaction")
		return ErrRetryMetricsAggregation
	}

	t.Log().Debug().Msg("completed computing metrics aggregations")
	return nil
}

// ############################################################################
// Helpers
// ############################################################################

// Logging helper
func (t *MetricsAggregationTask) Log() *zerolog.Logger {
	logger := log.With().Str("run_id", t.RunID.String()).Logger()
	return &logger
}
