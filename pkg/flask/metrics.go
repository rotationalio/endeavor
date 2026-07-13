//go:build flask

// FIXME: (flask-v2-store) Retained Flask implementation is excluded from the default build behind the flask tag.

package flask

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/nlp/mathematics"
	"go.rtnl.ai/nlp/text"
	"go.rtnl.ai/nlp/vector"
	"go.rtnl.ai/nlp/vectorize"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/stats"
)

// ############################################################################
// Hardcoded Computed Metrics
// ############################################################################

// Returns a hardcoded slice of [enum.MetricTypeComputed] type [models.Metric]s.
func ListComputedMetrics() []*models.Metric {
	return []*models.Metric{
		{
			Criterion: models.Criterion{
				Name:        "Flesch-Kincaid Grade Level",
				Description: "The Flesch-Kincaid Grade Level is a readability score that corresponds to the U.S. grade level required to understand the text. A lower score indicates easier readability, while a higher score indicates difficult to understand text.",
				Type:        enum.MetricTypeGradeLevel,
			},
		},

		{
			Criterion: models.Criterion{
				Name:        "Flesch Reading Ease",
				Description: "The Flesch Reading Ease is a readability score that indicates how easy or difficult a text is to read. The score ranges from 0 to 100, with higher scores indicating easier readability.",
				Type:        enum.MetricTypeReadingEase,
			},
		},
		{
			Criterion: models.Criterion{
				Name:        "Word Token Count",
				Description: "The word token count is the number of words present in a text.",
				Type:        enum.MetricTypeWordTokenCount,
			},
		},
		{
			Criterion: models.Criterion{
				Name:        "Prompt-Response Coherence",
				Description: "The Prompt-Response Coherence is a similarity score that measures how well an LLMs output corresponds to the prompt given to the LLM.",
				Type:        enum.MetricPromptResponseCoherence,
			},
		},
	}
}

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
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.automated_metrics",
		trace.WithAttributes(
			attrs.ULID(resource.Generation, t.GenerationID),
			attrs.ULID(resource.Task, t.TaskID),
		))
	defer func() { spanEnd("automated metrics computed", err) }()

	t.Log().DebugContext(ctx, "computing automated metrics")

	// Initializations
	if t.tx, err = t.flask.store.Begin(ctx, store.WriteOpts); err != nil {
		return err
	}
	defer t.tx.Rollback()

	// Get the generation
	if t.generation, err = t.tx.RetrieveGeneration(t.GenerationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Generation must have been deleted, do not retry
			t.Log().WarnContext(ctx, "generation not found")
			return nil
		}

		t.Log().ErrorAttrs(ctx, "could not retrieve generation from the database",
			slog.String("generation_id", t.GenerationID.String()),
			slog.Any("err", err),
		)
		return ErrRetryAutomatedMetrics
	}

	// Load the metrics for the TaskID
	var metrics *models.MetricPage
	if metrics, err = t.tx.ListMetrics(t.TaskID, &models.ULIDCursor{}); err != nil {
		t.Log().ErrorAttrs(ctx, "could not list metrics for task",
			slog.String("task_id", t.TaskID.String()),
			slog.Any("err", err),
		)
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
					t.Log().WarnAttrs(ctx, fmt.Sprintf("error calculating metric '%s'", metric.Name),
						slog.String("metric_id", metric.ID.String()),
						slog.String("metric_type", metric.Type.String()),
						slog.Any("err", err),
					)
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			case enum.MetricTypeReadingEase:
				if score, err = t.readabilityFRE(); err != nil {
					t.Log().WarnAttrs(ctx, fmt.Sprintf("error calculating metric '%s'", metric.Name),
						slog.String("metric_id", metric.ID.String()),
						slog.String("metric_type", metric.Type.String()),
						slog.Any("err", err),
					)
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			case enum.MetricTypeWordTokenCount:
				if score, err = t.wordTokenCount(); err != nil {
					t.Log().WarnAttrs(ctx, fmt.Sprintf("error calculating metric '%s'", metric.Name),
						slog.String("metric_id", metric.ID.String()),
						slog.String("metric_type", metric.Type.String()),
						slog.Any("err", err),
					)
					// Errors returned from this function will not be fixed by a retry; ignore this metric for now
					continue
				}
			case enum.MetricPromptResponseCoherence:
				// This metric makes an external API call, so it will be enqueued
				// as a task.
				t.flask.queue.Queue(&PromptResponseCoherenceTask{
					GenerationID: t.generation.ID,
					TaskID:       t.generation.TaskID,
					MetricID:     metric.ID,
					flask:        t.flask,
				}, radish.WithContext(teltrace.DetachContextForAsync(ctx)),
					radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))
				continue // this metric score will be added by the task, so we're done now
			default:
				t.Log().WarnAttrs(ctx, "unhandled computation for automated metric",
					slog.String("metric_id", metric.ID.String()),
					slog.String("computation", metric.Type.String()),
				)
				continue
			}

			// Add the score to the generation
			t.generation.Scores[metric.ID] = score
		}
	}

	// Update the generation
	if err = t.tx.UpdateGeneration(t.generation); err != nil {
		t.Log().ErrorAttrs(ctx, "could not update generation with automated metrics", slog.Any("err", err))
		return ErrRetryAutomatedMetrics
	}

	// Commit the transaction
	if err = t.tx.Commit(); err != nil {
		t.Log().ErrorAttrs(ctx, "could not commit transaction", slog.Any("err", err))
		return ErrRetryAutomatedMetrics
	}

	t.Log().DebugAttrs(ctx, "computed generation metrics",
		slog.String("task_id", t.TaskID.String()),
		slog.String("generation_id", t.GenerationID.String()),
	)
	return nil
}

// Logging helper
func (t *AutomatedMetricsTask) Log() *rlog.Logger {
	return rlog.With(slog.String("generation_id", t.GenerationID.String()))
}

// ############################################################################
// AutomatedMetricsTask Computational Functions
//
// NOTE: If a computation is long-running, please create a new task for it such
// as the [PromptResponseCoherenceTask] which makes an external API call.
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
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.metrics_aggregation",
		trace.WithAttributes(
			attrs.ULID(resource.Run, t.RunID),
			attrs.ULID(resource.Task, t.TaskID),
		))
	defer func() { spanEnd("run metrics aggregation completed", err) }()

	t.Log().DebugContext(ctx, "computing metrics aggregations")

	// Initialize txn
	if t.tx, err = t.flask.store.Begin(ctx, store.WriteOpts); err != nil {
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
		t.Log().ErrorAttrs(ctx, "could not retrieve run from the database", slog.Any("err", err))
		return ErrRetryMetricsAggregation
	}

	// Load the metrics for the TaskID
	var metrics *models.MetricPage
	if metrics, err = t.tx.ListMetrics(t.TaskID, &models.ULIDCursor{}); err != nil {
		t.Log().ErrorAttrs(ctx, "could not list metrics for task",
			slog.String("task_id", t.TaskID.String()),
			slog.Any("err", err),
		)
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
		t.Log().ErrorAttrs(ctx, "could not list run tasks for run", slog.Any("err", err))
		return ErrRetryMetricsAggregation
	}

	// Aggregate the metrics for each generation
	for _, task := range tasks {
		if !task.GenerationID.Valid {
			// There should have been a generation created for this task
			t.Log().ErrorAttrs(ctx, "run task marked completed but no generation found",
				slog.String("test_case_id", task.TestCaseID.String()),
			)

			// No generation was created for this task yet, so continue
			continue
		}

		var generation *models.Generation
		if generation, err = t.tx.RetrieveGeneration(task.GenerationID.ULID); err != nil {
			if errors.Is(err, errors.ErrNotFound) {
				// Generation must have been deleted so skip it
				t.Log().WarnAttrs(ctx, "generation not found, skipping",
					slog.String("generation_id", task.GenerationID.ULID.String()))
				continue
			}

			t.Log().ErrorAttrs(ctx, "could not retrieve generation from the database",
				slog.String("generation_id", task.GenerationID.ULID.String()),
				slog.Any("err", err),
			)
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
		t.Log().DebugAttrs(ctx, fmt.Sprintf("finished aggregating scores for metric '%s'", metricNames[metricID]),
			slog.String("metric_id", metricID.String()),
			slog.String("scores", statsScores.String()),
		)
	}

	// Store the updated run
	if err = t.tx.UpdateRun(t.run); err != nil {
		t.Log().ErrorAttrs(ctx, "could not update run with metrics aggregations", slog.Any("err", err))
		return ErrRetryMetricsAggregation
	}

	if err = t.tx.Commit(); err != nil {
		t.Log().ErrorAttrs(ctx, "could not commit transaction", slog.Any("err", err))
		return ErrRetryMetricsAggregation
	}

	t.Log().DebugContext(ctx, "completed computing metrics aggregations")
	return nil
}

// Logging helper
func (t *MetricsAggregationTask) Log() *rlog.Logger {
	return rlog.With(slog.String("run_id", t.RunID.String()))
}

// ############################################################################
// Prompt-Response Coherence Metric Task
// ############################################################################

var ErrRetryPromptResponseCoherence = errors.New("retry prompt-response coherence task")

// Computes prompt-response coherence for a [models.Generation].
//
// NOTE: This task requires the following env vars to be set:
//   - VOYAGEAI_API_KEY
//   - VOYAGEAI_EMBEDDING_ENDPOINT
//   - VOYAGEAI_EMBEDDING_MODEL
type PromptResponseCoherenceTask struct {
	GenerationID ulid.ULID
	TaskID       ulid.ULID
	MetricID     ulid.ULID
	flask        *Flask
	tx           txn.Txn
	generation   *models.Generation
}

// Ensure PromptResponseCoherenceTask implements the [radish.Task] interface.
var _ radish.Task = (*PromptResponseCoherenceTask)(nil)

// Computes prompt-response coherence for a [models.Generation].
func (t *PromptResponseCoherenceTask) Do(ctx context.Context) (err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.prompt_response_coherence",
		trace.WithAttributes(
			attrs.ULID(resource.Generation, t.GenerationID),
			attrs.ULID(resource.Task, t.TaskID),
			attrs.ULID(resource.Metric, t.MetricID),
		))
	defer func() { spanEnd("prompt-response coherence computed", err) }()

	t.Log().DebugContext(ctx, "computing prompt-response coherence")

	// Initializations
	if t.tx, err = t.flask.store.Begin(ctx, store.WriteOpts); err != nil {
		t.Log().ErrorAttrs(ctx, "could not initialize db transaction", slog.Any("err", err))
		return err
	}
	defer t.tx.Rollback()

	// Get the generation
	if t.generation, err = t.tx.RetrieveGeneration(t.GenerationID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Generation must have been deleted, do not retry
			t.Log().WarnContext(ctx, "generation not found")
			return nil
		}

		t.Log().ErrorAttrs(ctx, "could not retrieve generation from the database", slog.Any("err", err))
		return ErrRetryPromptResponseCoherence
	}

	// Ensure there is a Scores map
	if t.generation.Scores == nil {
		t.generation.Scores = make(models.Scores, 1)
	}

	// Initialize the VoyageAI client
	// NOTE: the 'VOYAGEAI_*' env vars must be available for the client
	var voyageAI *vectorize.VoyageAIEmbedder
	if voyageAI, err = vectorize.NewVoyageAIEmbedder(); err != nil {
		// An error here is not likely to be retryable
		t.Log().ErrorAttrs(ctx, "could not initialize VoyageAIEmbedder", slog.Any("err", err))
		return err
	}

	// Get both embeddings at one time for the LLM prompt transcript and output
	var embeddings []vector.Vector
	if embeddings, err = voyageAI.VectorizeAll([]string{t.generation.RenderedPrompt.Transcript(), t.generation.Output}); err != nil || len(embeddings) != 2 {
		// An error making this request could be retryable
		t.Log().ErrorAttrs(ctx, "text embeddings request failed",
			slog.Any("err", err),
			slog.Int("len_embeddings", len(embeddings)),
		)
		return ErrRetryPromptResponseCoherence
	}

	// Calculate the cosine of the angle between the vectors as the similarity
	// NOTE: we're not using the [similarity.CosineSimilarizer] from NLP because
	// it would make 2 requests to VoyageAI rather than just the single request
	// made above using [vectorize.VoyageAIEmbedder.VectorizeAll].
	var score float64
	if score, err = vector.Cosine(embeddings[0], embeddings[1]); err != nil {
		// The error here would be "div/0" which is not retryable
		t.Log().ErrorAttrs(ctx, "failed to calculate cosine similarity", slog.Any("err", err))
		return err
	}

	// Add the similarity score to the generation (bound to the range [-1.0, 1.0])
	t.generation.Scores[t.MetricID] = mathematics.BoundToRange(score, -1.0, 1.0)

	// Update the generation
	if err = t.tx.UpdateGeneration(t.generation); err != nil {
		t.Log().ErrorAttrs(ctx, "could not update generation", slog.Any("err", err))
		return ErrRetryPromptResponseCoherence
	}

	// Commit the transaction
	if err = t.tx.Commit(); err != nil {
		t.Log().ErrorAttrs(ctx, "could not commit transaction", slog.Any("err", err))
		return ErrRetryPromptResponseCoherence
	}

	t.Log().DebugContext(ctx, "computed prompt-response coherence")
	return nil
}

// Logging helper
func (t *PromptResponseCoherenceTask) Log() *rlog.Logger {
	return rlog.With(
		slog.String("task_id", t.TaskID.String()),
		slog.String("generation_id", t.GenerationID.String()),
		slog.String("metric_id", t.MetricID.String()),
		slog.String("metric_name", enum.MetricPromptResponseCoherence.String()),
	)
}
