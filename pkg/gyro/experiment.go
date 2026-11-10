package gyro

import (
	"context"
	"database/sql"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/attachments"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/filter"

	"go.rtnl.ai/ulid"
)

// ExperimentPreflight checks if an experiment can be run without executing it.
func ExperimentPreflight(ctx context.Context, tx *store.Txn, experiment *models.Experiment) (err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.experiment_preflight", trace.WithAttributes(
		attrs.ULID(resource.Experiment, experiment.ID),
	))
	defer func() { spanEnd("experiment preflight completed", err) }()

	if !experiment.ModelID.Valid {
		return errors.ErrMissingModel
	}

	var model *models.Model
	if model, err = tx.RetrieveModel(experiment.ModelID.ULID); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.model_retrieval_failed", attribute.String("error.message", err.Error()))
		return err
	}

	if model.Restricted {
		return errors.ErrModelRestricted
	}

	// Validate that the model supports this experiment.
	if err = experiment.ValidateModel(model); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.model_validation_failed", attribute.String("error.message", err.Error()))
		return errors.Join(errors.ErrInvalidModel, err)
	}
	experiment.Model = model

	var t *task.Task
	if t, err = experiment.Horizon(); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.experiment_conversion_failed", attribute.String("error.message", err.Error()))
		return err
	}

	// Validate the model's provider.
	if err = ResolveProvider(ctx, tx, t.Provider); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.provider_resolution_failed", attribute.String("error.message", err.Error()))
		return err
	}

	useDecisionsAPIType(t)

	// Validate that the provider can perform the task.
	if err = t.Validate(); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.task_validation_failed", attribute.String("error.message", err.Error()))
		return errors.Join(errors.ErrIncompatibleProvider, err)
	}

	// TODO: Validate capabilities.

	// Retrieve experiment test cases.
	var etcs []*models.ExperimentTestCase
	if etcs, err = tx.MaterializeExperimentTestCases(filter.Where("experiment_id", filter.Eq, experiment.ID)); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.test_cases_retrieval_failed", attribute.String("error.message", err.Error()))
		return err
	}

	if len(etcs) == 0 {
		return errors.ErrNoTestCases
	}

	// All the test cases should render without errors.
	for _, etc := range etcs {
		var tcv *models.TestCaseVersion
		if tcv, err = tx.RetrieveTestCaseVersion(etc.TestCaseVersionID); err != nil {
			teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.test_case_version_retrieval_failed", attribute.String("error.message", err.Error()))
			return err
		}

		var input *task.Input
		if input, err = tcv.Horizon(); err != nil {
			teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.test_case_version_conversion_failed", attribute.String("error.message", err.Error()))
			return err
		}

		if _, err = t.Prompts.Render(input.Context); err != nil {
			teltrace.AddSpanEvent(ctx, "gyro.experiment_preflight.prompt_rendering_failed", attribute.String("error.message", err.Error()))
			return errors.Join(errors.ErrPromptRender, err)
		}
	}
	return nil
}

// ExecuteExperiment prepares an experiment, runs it through the shared
// [Horizon.Run], and persists its generation.
func (g *Gyro) ExecuteExperiment(ctx context.Context, etc *models.ExperimentTestCase) (generation *models.Generation, err error) {
	// Start a span with the experiment ID.
	var experimentID ulid.ULID
	if etc != nil && etc.Experiment != nil {
		experimentID = etc.Experiment.ID
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.execute_experiment", trace.WithAttributes(
		attrs.ULID(resource.Experiment, experimentID),
	))
	defer func() { spanEnd("experiment execution completed", err) }()

	// Check if the experiment test case can be executed.
	if etc == nil || etc.Experiment == nil || etc.TestCaseVersion == nil || etc.TestCase == nil || etc.Experiment.Model == nil {
		return nil, errors.ErrCannotExecuteExperiment
	}

	// Check if the context is canceled before proceeding.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	// Resolve the Horizon task from the experiment.
	var t *task.Task
	if t, err = etc.Experiment.Horizon(); err != nil {
		return nil, err
	}

	// Ensure that the generation row is created with the experiment ID.
	generation = &models.Generation{
		ExperimentID: ulid.NullULID{ULID: etc.Experiment.ID, Valid: !etc.Experiment.ID.IsZero()},
	}

	// Add the title from the test case if available.
	if etc.TestCase != nil && etc.TestCase.Title != "" {
		generation.Title = sql.NullString{String: etc.TestCase.Title, Valid: true}
	}

	// Resolve the Horizon input from the test case version.
	var input *task.Input
	if input, err = etc.TestCaseVersion.Horizon(); err != nil {
		return nil, err
	}

	// Add attachments from the test case version if available. Keep the
	// original media records on the generation so persistence can link them
	// without creating duplicate media rows or blobs.
	if len(etc.TestCaseVersion.Attachments) > 0 {
		generation.InputAttachments = etc.TestCaseVersion.Attachments
		input.Attachments = make([]*attachments.Attachment, 0, len(etc.TestCaseVersion.Attachments))
		for _, media := range etc.TestCaseVersion.Attachments {
			attachment := &attachments.Attachment{
				ContentType: media.ContentType.String(),
				Filename:    media.Name,
			}

			// Create the grant URL for the media attachment.
			// TODO: Should the request properties (time, uses) be configurable?
			req := mediaserve.IssueRequest{
				MediaID: media.ID,
				TTL:     time.Minute * 2,
				MaxUses: 1,
			}
			if attachment.URL, err = mediaserve.Issue(ctx, req); err != nil {
				return nil, err
			}
			input.Attachments = append(input.Attachments, attachment)
		}
	}

	// Execute the Horizon task and return the generation committed by its runner.
	runner := newExperimentRunner(g, generation, etc.Experiment.Model.ID)
	_, err = g.horizon.Run(ctx, input, t, runner)
	return runner.persisted, err
}
