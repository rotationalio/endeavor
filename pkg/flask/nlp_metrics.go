package flask

import (
	"context"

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

var ErrRetryNLPMetrics = errors.New("retry nlp generation metrics task")

// Adds NLP metrics to a [models.Generation].
type NLPGenerationMetricsTask struct {
	GenerationID ulid.ULID
	flask        *Flask
	ctx          context.Context
	tx           txn.Txn
	generation   *models.Generation
	text         *text.Text
}

// Ensure NLPMetricsTask implements the [radish.Task] interface.
var _ radish.Task = (*NLPGenerationMetricsTask)(nil)

// Runs NLP metrics for a [models.Generation].
func (t *NLPGenerationMetricsTask) Do(ctx context.Context) (err error) {
	t.Log().Debug().Msg("running nlp metrics for generation")

	// Initializations
	if t.tx, err = t.flask.store.Begin(true); err != nil {
		return err
	}
	defer t.tx.Rollback()

	// Get the generation
	if t.generation, err = t.tx.GetGeneration(ctx, t.GenerationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Generation must have been deleted, do not retry
			t.Log().Warn().Msg("generation not found")
			return nil
		}

		t.Log().Error().Err(err).Str("generation_id", t.GenerationID.String()).Msg("could not retrieve generation from the database")
		return ErrRetryNLPMetrics
	}

	// Create a Text for the generation output
	if t.text, err = text.New(t.generation.Output); err != nil {
		return err
	}

	// Save the context
	t.ctx = ctx

	// Compute metrics
	if err = t.readabilityMetrics(); err != nil {
		return err
	}

	// Update the generation
	if err = t.tx.UpdateGeneration(ctx, t.generation); err != nil {
		t.Log().Error().Err(err).Msg("could not update generation with nlp metrics")
		return ErrRetryNLPMetrics
	}

	// Commit the transaction
	if err = t.tx.Commit(); err != nil {
		t.Log().Error().Err(err).Msg("could not commit transaction")
		return ErrRetryNLPMetrics
	}

	t.Log().Debug().Msg("completed nlp metrics for generation")
	return nil
}

// ############################################################################
// Readability
// ############################################################################

// Computes readability metrics for the generation.
func (t *NLPGenerationMetricsTask) readabilityMetrics() (err error) {
	// Flesch-Kincaid grade level
	if err = t.readabilityFKGL(); err != nil {
		return err
	}

	// Flesch reading ease
	if err = t.readabilityFRE(); err != nil {
		return err
	}

	return nil
}

// Computes Flesch-Kincaid grade level for the generation.
func (t *NLPGenerationMetricsTask) readabilityFKGL() (err error) {
	// Compute score
	fkreScore := t.text.FleschKincaidGradeLevel()

	// Create metric
	fkreMetric := &models.Metric{
		Criterion: models.Criterion{
			Name:        "FKGL",
			Description: "Flesch-Kincaid grade level",
			Type:        enum.MetricTypeComputed,
		},
		TaskID: t.GenerationID,
	}

	if err = t.tx.CreateMetric(t.ctx, fkreMetric); err != nil {
		return err
	}

	// Add metric score to generation
	t.generation.Scores[fkreMetric.ID] = fkreScore

	return nil
}

// Computes Flesch reading ease for the generation.
func (t *NLPGenerationMetricsTask) readabilityFRE() (err error) {
	// Compute score
	freScore := t.text.FleschKincaidReadingEase()

	// Create metric
	freMetric := &models.Metric{
		Criterion: models.Criterion{
			Name:        "FRE",
			Description: "Flesch reading ease",
			Type:        enum.MetricTypeComputed,
		},
		TaskID: t.GenerationID,
	}

	if err = t.tx.CreateMetric(t.ctx, freMetric); err != nil {
		return err
	}

	// Add metric score to generation
	t.generation.Scores[freMetric.ID] = freScore

	return nil
}

// ############################################################################
// Helpers
// ############################################################################

// Logging helper
func (t *NLPGenerationMetricsTask) Log() *zerolog.Logger {
	logger := log.With().Str("generation_id", t.GenerationID.String()).Logger()
	return &logger
}
