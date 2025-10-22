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
	"go.rtnl.ai/nlp/text"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/stats"
)

// ############################################################################
// Automated Metrics Task
// ############################################################################

var ErrRetryAutomatedMetrics = errors.New("retry automated metrics task")

// Computes the automated metrics for a [models.Generation].
type AutomatedMetricsTask struct {
	GenerationID ulid.ULID
	TaskID       ulid.ULID
	flask        *Flask
	tx           txn.Txn
	generation   *models.Generation
	text         *text.Text
}

// Ensure AutomatedMetricsTask implements the [radish.Task] interface.
var _ radish.Task = (*AutomatedMetricsTask)(nil)

// Computes automated metrics for a [models.Generation].
func (t *AutomatedMetricsTask) Do(ctx context.Context) (err error) {
	t.Log().Debug().Msg("computing automated metrics")

	// Initializations
	if t.tx, err = t.flask.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		return err
	}
	defer t.tx.Rollback()

	// Get the generation
	if t.generation, err = t.tx.RetrieveGeneration(t.GenerationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Generation must have been deleted, do not retry
			t.Log().Warn().Msg("generation not found")
			return nil
		}

		t.Log().Error().Err(err).Str("generation_id", t.GenerationID.String()).Msg("could not retrieve generation from the database")
		return ErrRetryAutomatedMetrics
	}

	// Load the metrics for the TaskID
	var metrics *models.MetricPage
	if metrics, err = t.tx.ListMetrics(t.TaskID, &models.ULIDCursor{}); err != nil {
		t.Log().Error().Str("task_id", t.TaskID.String()).Err(err).Msg("could not list metrics for task")
		return ErrRetryAutomatedMetrics
	}

	// Ensure there is a Scores map
	if t.generation.Scores == nil {
		t.generation.Scores = make(models.Scores, len(metrics.Metrics))
	}

	// Process each metric
	for _, metric := range metrics.Metrics {
		var (
			score float64
			err   error
		)

		// Check if the generation already has a computed score
		if _, ok := t.generation.Scores[metric.ID]; ok {
			continue
		}

		// Handle computed metrics
		if metric.Type >= enum.MetricTypeComputed {
			// Compute the score using the configured computation
			switch metric.Type {
			case enum.MetricTypeGradeLevel:
				if score, err = t.readabilityFKGL(); err != nil {
					t.Log().Warn().Str("metric_id", metric.ID.String()).Str("metric_type", metric.Type.String()).Msgf("error calculating metric '%s'", metric.Name)
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			case enum.MetricTypeReadingEase:
				if score, err = t.readabilityFRE(); err != nil {
					t.Log().Warn().Str("metric_id", metric.ID.String()).Str("metric_type", metric.Type.String()).Msgf("error calculating metric '%s'", metric.Name)
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			case enum.MetricTypeWordTokenCount:
				if score, err = t.wordTokenCount(); err != nil {
					t.Log().Warn().Str("metric_id", metric.ID.String()).Str("metric_type", metric.Type.String()).Msgf("error calculating metric '%s'", metric.Name)
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			default:
				t.Log().Warn().Str("metric_id", metric.ID.String()).Str("computation", metric.Type.String()).Msg("unhandled computation for automated metric")
				continue
			}

			// Add the score to the generation
			t.generation.Scores[metric.ID] = score
		}
	}

	// Update the generation
	if err = t.tx.UpdateGeneration(t.generation); err != nil {
		t.Log().Error().Err(err).Msg("could not update generation with automated metrics")
		return ErrRetryAutomatedMetrics
	}

	// Commit the transaction
	if err = t.tx.Commit(); err != nil {
		t.Log().Error().Err(err).Msg("could not commit transaction")
		return ErrRetryAutomatedMetrics
	}

	t.Log().Debug().Str("task_id", t.TaskID.String()).Str("generation_id", t.GenerationID.String()).Msg("computed generation metrics")
	return nil
}

// Logging helper
func (t *AutomatedMetricsTask) Log() *zerolog.Logger {
	logger := log.With().Str("generation_id", t.GenerationID.String()).Logger()
	return &logger
}

// ############################################################################
// NLP Computational Functions
// ############################################################################

// Computes Flesch-Kincaid grade level for the generation.
func (t *AutomatedMetricsTask) readabilityFKGL() (score float64, err error) {
	// Create the NLP [text.Text] if necessary (the FKGL computation can use any
	// configuration of the [text.Text] as long at it's initialized)
	if t.text == nil {
		if t.text, err = text.New(t.generation.Output); err != nil {
			// Don't retry the metric
			return 0.0, err
		}
	}

	// Compute the score
	return t.text.FleschKincaidGradeLevel(), nil
}

// Computes Flesch reading ease for the generation.
func (t *AutomatedMetricsTask) readabilityFRE() (score float64, err error) {
	// Create the NLP [text.Text] if necessary (the FRE computation can use any
	// configuration of the [text.Text] as long at it's initialized)
	if t.text == nil {
		if t.text, err = text.New(t.generation.Output); err != nil {
			// Don't retry the metric
			return 0.0, err
		}
	}

	// Compute the score
	return t.text.FleschKincaidReadingEase(), nil
}

// Computes word token count.
func (t *AutomatedMetricsTask) wordTokenCount() (score float64, err error) {
	// Create the NLP [text.Text] if necessary (this computation can use any
	// configuration of the [text.Text] as long at it's initialized)
	if t.text == nil {
		if t.text, err = text.New(t.generation.Output); err != nil {
			// Don't retry the metric
			return 0.0, err
		}
	}

	// Compute the score
	return float64(t.text.WordCount()), nil
}

// ############################################################################
// Metrics Aggregation Task
// ############################################################################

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

// Logging helper
func (t *MetricsAggregationTask) Log() *zerolog.Logger {
	logger := log.With().Str("run_id", t.RunID.String()).Logger()
	return &logger
}
