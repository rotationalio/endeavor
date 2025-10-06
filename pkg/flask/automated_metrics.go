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
)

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
		if metric.Type == enum.MetricTypeComputed {
			// Compute the score using the configured computation
			switch metric.Computation {
			case enum.ComputationFKGL:
				if score, err = t.readabilityFKGL(); err != nil {
					t.Log().Warn().Str("metric_id", metric.ID.String()).Msg("could not compute the FKGL automated metric")
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			case enum.ComputationFRE:
				if score, err = t.readabilityFRE(); err != nil {
					t.Log().Warn().Str("metric_id", metric.ID.String()).Msg("could not compute the FRE automated metric")
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			default:
				t.Log().Warn().Str("metric_id", metric.ID.String()).Str("computation", metric.Computation.String()).Msg("unhandled computation for automated metric")
				continue
			}
		}

		// Add the score to the generation
		t.generation.Scores[metric.ID] = score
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

// ############################################################################
// Helpers
// ############################################################################

// Logging helper
func (t *AutomatedMetricsTask) Log() *zerolog.Logger {
	logger := log.With().Str("generation_id", t.GenerationID.String()).Logger()
	return &logger
}
