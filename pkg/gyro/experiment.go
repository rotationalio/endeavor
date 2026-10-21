package gyro

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/attachments"
	horizonconfig "go.rtnl.ai/horizon/config"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/task"

	"go.rtnl.ai/ulid"
)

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

	// Load the Horizon configuration to retrieve the finalization time.
	conf, err := horizonconfig.Get()
	if err != nil {
		return nil, fmt.Errorf("load Horizon configuration: %w", err)
	}
	finalizationTimeout := conf.FinalizeTimeout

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

	// Add attachments from the test case version if available.
	if len(etc.TestCaseVersion.Attachments) > 0 {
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

	// Set the input context and model from the Horizon task.
	if input != nil {
		if err = generation.Context.MarshalFrom(input.Context); err != nil {
			return nil, err
		}
	}

	// Set the model from the Horizon task.
	if err = generation.Model.MarshalFrom(t.Model); err != nil {
		return nil, err
	}

	// Set the input and output modality from the Horizon task.
	if t.Input != nil {
		generation.InputModality = modality.NullModality{Modality: t.Input.Modality, Valid: !t.Input.Modality.IsZero()}
	}
	if t.Output != nil {
		generation.OutputModality = modality.NullModality{Modality: t.Output.Modality, Valid: !t.Output.Modality.IsZero()}
	}

	// Execute the Horizon task and handle the result.
	var (
		result     *task.Output
		execErr    error
		providerID ulid.ULID
	)

	started := time.Now()
	if t.Provider, execErr = g.resolveExperimentProvider(ctx, etc.Experiment.Model.ID); execErr != nil {
		// Provider preparation failed so we'll skip even trying to run the
		// task and create an artificial result.
		result = &task.Output{Started: started, Finished: time.Now()}
	} else {
		providerID = t.Provider.ID
		runner := &Runner{gyro: g, kind: executionKindExperiment}
		result, execErr = g.horizon.Run(ctx, input, t, runner)
		if result == nil {
			// Horizon rejected the run before execution started; no generation
			// was produced and no runner finalization took place.
			return nil, execErr
		}
		result.Started = started
	}

	// Use a fresh deadline based on the finalization timeout of horizon because
	// effectively we're doing that here for one-off Experiment executions.
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finalizationTimeout)
	defer cancel()
	return g.persistGeneration(persistCtx, generation, result, execErr, providerID, etc.Experiment.Model.ID)
}
