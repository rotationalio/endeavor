package flask

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"slices"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
)

// ############################################################################
// Generation Task
// ############################################################################

var ErrRetryGenerationTask = errors.New("generation task failed and should be retried")

var aiFailureErrors = []error{
	ai.ErrModelNotFound, ai.ErrBadRequest, ai.ErrUnauthorized,
	ai.ErrInsufficientBalance, ai.ErrNotSupported, ai.ErrRateLimited,
}

// A generation task executes an inference request for a given run and test case and
// saves the result to the database. After the inference is successfully completed,
// the experiment is updated with the current status of the run.
type GenerationTask struct {
	Task       *models.RunTask
	LLM        *models.LLM
	flask      *Flask
	run        *models.Run
	testCase   *models.TestCase
	experiment *models.Experiment
	generation *models.Generation
}

// Ensure GenerationTask implements the radish.Task interface.
var _ radish.Task = (*GenerationTask)(nil)

// Do executes the generation task by performing the inference request and saving
// the result to the database. Any errors it returns will cause the task to be retried
// according to the retry policy defined when the task was enqueued. If the task does
// not return an error, it is assumed to have completed successfully, even though it
// could mean that the generation is in an error state.
//
// TODO: if we get to max retries we need to mark the generation as canceled.
func (t *GenerationTask) Do(ctx context.Context) (err error) {
	kvs := teltrace.UlidAttrs("run.id", t.Task.RunID)
	kvs = append(kvs, teltrace.UlidAttrs("testcase.id", t.Task.TestCaseID)...)
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.generation",
		trace.WithAttributes(kvs...))
	defer func() { spanEnd("generation task completed", err) }()

	// Fetch the run, testCase, and experiment from the database
	if err = t.fetchAssociations(ctx); err != nil {
		t.Log().ErrorAttrs(ctx, "could not fetch associations for generation task", slog.Any("err", err))
		return ErrRetryGenerationTask
	}

	// Check the task status
	if t.Task.Status >= enum.TaskStatusCompleted {
		t.Log().InfoAttrs(ctx, "task is already completed, skipping",
			slog.String("status", t.Task.Status.String()),
			slog.String("run_id", t.Task.RunID.String()),
			slog.String("testcase_id", t.Task.TestCaseID.String()),
		)
		return nil
	}

	t.generation = &models.Generation{
		TaskID:       t.experiment.TaskID,
		ExperimentID: t.experiment.ID,
		Name:         t.testCase.Name,
		ModelParams:  t.LLM.GetParameters(),
		OutputType:   t.testCase.OutputType,
	}
	t.generation.SetLLM(t.LLM)

	// Render the prompt for the test case.
	// If the prompt cannot be rendered, then mark the generation as failed and do not
	// retry the generation task in the future.
	if t.generation.RenderedPrompt, err = t.experiment.Prompts.Render(t.testCase.InputContext); err != nil {
		t.Log().WarnAttrs(ctx, "could not construct context for generation", slog.Any("err", err))
		if err = t.generationFailed(ctx, err); err != nil {
			t.Log().ErrorAttrs(ctx, "could not mark generation as failed", slog.Any("err", err))
		}
		return nil
	}

	// Perform the inference for the test case. If we cannot reach the inference server
	// return an error to retry the task. If there is some other type of error that
	// requires manual intervention, then mark the generation as failed and do not
	// return an error to retry the task.
	if err = t.inference(ctx); err != nil {
		// These errors require manual intervention and should not be retried automatically.
		if errors.In(err, aiFailureErrors...) {
			t.Log().WarnAttrs(ctx, "generation failed due to inference error", slog.Any("err", err))
			if err = t.generationFailed(ctx, err); err != nil {
				t.Log().ErrorAttrs(ctx, "could not mark generation as failed", slog.Any("err", err))
			}
			return nil
		} else {
			t.Log().ErrorAttrs(ctx, "generation failed due to unknown error", slog.Any("err", err))
		}

		// For any other kind of error, we should retry the task.
		// NOTE: we don't retry the task because the next retry will get or create the
		// same generation and update that generation record.
		return ErrRetryGenerationTask
	}

	// Update the generation in the database with the results of the inference.
	if err = t.flask.store.CreateGeneration(ctx, t.generation); err != nil {
		// NOTE: if the generation cannot be updated, we retry the task in hopes that
		// another inference will update the generation record.
		t.Log().ErrorAttrs(ctx, "could not update generation after inference", slog.Any("err", err))
		return ErrRetryGenerationTask
	}

	// Update the run task to mark it as completed successfully.
	t.Task.Status = enum.TaskStatusCompleted
	t.Task.GenerationID = ulid.NullULID{ULID: t.generation.ID, Valid: true}
	if err = t.flask.store.UpdateRunTask(ctx, t.Task); err != nil {
		// NOTE: if the run task cannot be updated, we retry the task in hopes that
		// another inference will update the run task record.
		t.Log().ErrorAttrs(ctx, "could not update run task after generation", slog.Any("err", err))
		return ErrRetryGenerationTask
	}

	// Update the experiment and run status with the new generation information.
	// NOTE: if this errors do not retry the generation task, hopefully another
	// inference will update the status of the run and experiment.
	if err = t.updateRunStatus(ctx); err != nil {
		t.Log().ErrorAttrs(ctx, "could not update run status after generation", slog.Any("err", err))
	}

	// Enqueue an automated metrics task to score this Generation.
	t.flask.queue.Queue(&AutomatedMetricsTask{
		GenerationID: t.generation.ID,
		TaskID:       t.experiment.TaskID,
		flask:        t.flask,
	}, radish.WithContext(teltrace.DetachContextForAsync(ctx)),
		radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))

	// Success! Cleanup the task to free up memory.
	// NOTE: do not cleanup if the task has to be retried.
	t.Cleanup()
	return nil
}

func (t *GenerationTask) Log() *rlog.Logger {
	var generationID string
	if t.generation != nil {
		generationID = t.generation.ID.String()
	}
	return rlog.With(
		slog.String("run_id", t.Task.RunID.String()),
		slog.String("test_case_id", t.Task.TestCaseID.String()),
		slog.String("generation_id", generationID),
		slog.String("task", "generation"),
	)
}

// Cleanup attempts to free up memory by setting all internal references to nil.
func (t *GenerationTask) Cleanup() {
	t.flask = nil
	t.run = nil
	t.testCase = nil
	t.generation = nil
	t.experiment = nil
	t.LLM = nil
}

// Fetch associations gathers the related models needed to execute the generation task.
func (t *GenerationTask) fetchAssociations(ctx context.Context) (err error) {
	// Cleanup any existing references to free up memory.
	t.run = nil
	t.testCase = nil
	t.experiment = nil

	var tx txn.Txn
	if tx, err = t.flask.store.Begin(ctx, store.ReadOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	// Refresh the task status from the database in case it has changed.
	if t.Task, err = tx.RetrieveRunTask(t.Task.RunID, t.Task.TestCaseID); err != nil {
		return errors.Fmt("could not retrieve run task for run %s and test case %s: %w",
			t.Task.RunID, t.Task.TestCaseID, err)
	}

	if t.run, err = tx.RetrieveRun(t.Task.RunID); err != nil {
		return errors.Fmt("could not retrieve run %s: %w", t.Task.RunID, err)
	}

	if t.testCase, err = tx.RetrieveTestCase(t.Task.TestCaseID); err != nil {
		return errors.Fmt("could not retrieve test case %s: %w", t.Task.TestCaseID, err)
	}

	if t.experiment, err = tx.RetrieveExperiment(t.run.ExperimentID); err != nil {
		return errors.Fmt("could not retrieve experiment %s: %w", t.run.ExperimentID, err)
	}

	if err = t.retrieveCapabilityAssociations(tx); err != nil {
		return errors.Fmt("could not retrieve capability associations for experiment %s: %w", t.run.ExperimentID, err)
	}

	return tx.Commit()
}

// Perform an inference request using the LLM and the rendered prompt.
func (t *GenerationTask) inference(ctx context.Context) (err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.generation.inference",
		trace.WithAttributes(teltrace.UlidAttrs("run.id", t.Task.RunID)...))
	defer func() { spanEnd("inference completed", err) }()

	// Options
	opts := []ai.Option{
		ai.ReturnUsage(),
		ai.WithParams(t.generation.ModelParams),
		ai.WithAPIKey(t.LLM.APIKey()),
	}

	// Prepare tools
	toolsMap := make(map[string]*models.MCPTool, 0)
	if !t.experiment.AvailableCapabilities.IsZero() && t.experiment.AssociatedCapabilities() != nil {
		toolAssociations := t.experiment.AssociatedCapabilities().Tools
		tools := make([]*ai.Tool, 0, len(toolAssociations))
		for _, tool := range toolAssociations {
			tools = append(tools, &ai.Tool{
				Type: "function",
				Function: ai.ToolFunction{
					Name:        tool.Name,
					Description: tool.Description,
					Parameters:  json.RawMessage(tool.InputSchema)},
			})
			toolsMap[tool.Name] = tool
		}
		opts = append(opts, ai.WithTools(tools))
	}
	span.SetAttributes(teltrace.EndeavorInt("inference.tool_count", len(toolsMap)))

	messages := t.generation.RenderedPrompt.Messages()

	start := time.Now()
	toolCycles := 0
	t.generation.InputTokens = 0
	t.generation.OutputTokens = 0
	t.generation.TotalTokens = 0
	t.generation.APICost = 0.0
	t.generation.EnergyCost = 0.0
	var response *ai.ChatResponse
	for {
		var done bool
		ctx, messages, toolCycles, response, done, err = t.inferenceLoopRound(ctx, messages, toolCycles, opts, toolsMap)
		if err != nil {
			return err
		}
		if done {
			break
		}
	}

	infAttrs := slices.Concat(
		teltrace.UlidAttrs("generation.id", t.generation.ID),
		[]attribute.KeyValue{
			teltrace.EndeavorString("inference.llm.slug", t.LLM.Slug),
			teltrace.EndeavorString("inference.response_id", response.ID),
		},
	)
	span.SetAttributes(infAttrs...)

	// TODO: capture multiple generations here?
	t.generation.Output = response.Choices[0].Message.Content
	t.generation.InferenceStart = start
	t.generation.Latency = time.Since(start)

	return nil
}

// inferenceLoopRound runs one ChatComplete and, if the model requests tool_calls, executes
// each tool with its own span. done is true when the model finished without tool_calls.
func (t *GenerationTask) inferenceLoopRound(
	ctx context.Context,
	messages []*ai.ChatMessage,
	toolCycles int,
	opts []ai.Option,
	toolsMap map[string]*models.MCPTool,
) (
	ctxOut context.Context,
	messagesOut []*ai.ChatMessage,
	toolCyclesOut int,
	responseOut *ai.ChatResponse,
	done bool,
	err error,
) {
	// Start a span
	ctx, loopSpan, loopSpanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.generation.inference.loop",
		trace.WithAttributes(teltrace.EndeavorInt("inference.loop.cycle", toolCycles)))
	loopCtx := ctx
	defer func() { loopSpanEnd("inference loop iteration completed", err) }()
	ctxOut = ctx

	// Check for context errors
	if err = ctx.Err(); err != nil {
		messagesOut = messages
		toolCyclesOut = toolCycles
		return
	}

	// Perform the inference request
	var response *ai.ChatResponse
	if response, err = t.flask.router.ChatComplete(ctx, t.LLM.Slug, messages, opts...); err != nil {
		messagesOut = messages
		toolCyclesOut = toolCycles
		return
	}

	// Check for no completions
	if len(response.Choices) == 0 {
		err = ai.ErrNoCompletions
		messagesOut = messages
		toolCyclesOut = toolCycles
		return
	}

	// Update the generation statistics
	t.generation.InputTokens += response.Usage.InputTokens
	t.generation.OutputTokens += response.Usage.OutputTokens
	t.generation.TotalTokens += response.Usage.TotalTokens
	t.generation.APICost += response.Usage.APICost
	t.generation.EnergyCost += response.Usage.EnergyCost

	loopSpan.SetAttributes(teltrace.EndeavorInt64("inference.input_tokens", t.generation.InputTokens))
	loopSpan.SetAttributes(teltrace.EndeavorInt64("inference.output_tokens", t.generation.OutputTokens))
	loopSpan.SetAttributes(teltrace.EndeavorInt64("inference.total_tokens", t.generation.TotalTokens))
	loopSpan.SetAttributes(teltrace.EndeavorFloat64("inference.api_cost", t.generation.APICost))
	loopSpan.SetAttributes(teltrace.EndeavorFloat64("inference.energy_cost", t.generation.EnergyCost))

	// Add the first message to the output
	//TODO: collect multiple generations here?
	messagesOut = append(messages, &response.Choices[0].Message)

	// Check if the generation is complete
	if response.Choices[0].FinishReason != "tool_calls" {
		responseOut = response
		done = true
		toolCyclesOut = toolCycles
		return
	}

	// Check if the tool call limit has been exceeded
	toolCyclesOut = toolCycles + 1
	if toolCyclesOut >= 7 {
		loopSpan.SetAttributes(teltrace.EndeavorBool("inference.loop.tool_call_limit_exceeded", true))
		err = ai.ErrToolCallLimitExceeded
		return
	}

	// Execute each tool call with its own span
	for _, call := range response.Choices[0].Message.ToolCalls {
		ctx, _, toolSpanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.generation.inference.loop.tool_call",
			trace.WithAttributes(
				teltrace.EndeavorString("inference.loop.tool_call.id", call.ID),
				teltrace.EndeavorString("inference.loop.tool_call.function", call.Function.Name),
			))
		var toolCallErr error
		func() {
			defer func() {
				toolSpanEnd("tool call completed", toolCallErr)
				teltrace.AddSpanEvent(loopCtx, "inference.loop.tool_finished",
					teltrace.EndeavorString("function", call.Function.Name),
					teltrace.EndeavorBool("ok", toolCallErr == nil),
				)
			}()

			var (
				tool *models.MCPTool
				ok   bool
			)

			toolMsg := &ai.ChatMessage{
				Role:       horizon.RoleTool,
				Content:    "",
				ToolCallID: call.ID,
			}

			if tool, ok = toolsMap[call.Function.Name]; !ok {
				toolMsg.Content = "error: there is no tool with the name " + call.Function.Name
			} else if toolMsg.Content, toolCallErr = mcp.CallTool(ctx, tool, json.RawMessage(call.Function.Arguments)); toolCallErr != nil {
				toolMsg.Content = "tool call returned the following error: " + toolCallErr.Error()
			}

			messagesOut = append(messagesOut, toolMsg)
			rlog.TraceAttrs(ctx, "tool call completed (more details)",
				slog.String("function_name", call.Function.Name),
				slog.String("function_args", call.Function.Arguments),
				slog.String("tool_response_content", toolMsg.Content),
			)
		}()
	}

	// Set the final output parameters
	ctxOut = ctx
	responseOut = response
	return
}

// If the generation failed, mark it as such in the database and update the experiment
// and run statuses since there won't be a retry, the run can be marked complete.
func (t *GenerationTask) generationFailed(ctx context.Context, genErr error) (err error) {
	t.Task.Status = enum.TaskStatusFailed
	t.Task.Error = sql.NullString{String: genErr.Error(), Valid: true}
	t.generation.Error = t.Task.Error

	if err = t.flask.store.CreateGeneration(ctx, t.generation); err != nil {
		return err
	}

	// Update the experiment and run status with the failure information.
	if err = t.updateRunStatus(ctx); err != nil {
		return err
	}
	return nil
}

// This method uses the Check methodology on the CheckExperimentStatusTask to update
// the status of the run and experiment based on the current state of the generations.
// It does not re-enqueue the check task, since this is part of the generation task
// and is not a stand alone run status check.
func (t *GenerationTask) updateRunStatus(ctx context.Context) (err error) {
	checkTask := &CheckExperimentStatusTask{
		RunID: t.run.ID,
		flask: t.flask,
	}
	return checkTask.Check(ctx)
}

// Retrieves and sets the MCP associations for this task's experiment's
// available capabilities.
func (t *GenerationTask) retrieveCapabilityAssociations(tx txn.Txn) (err error) {
	if t.experiment.AvailableCapabilities.IsZero() {
		return nil
	}

	caps := &models.CapabilityAssociations{}

	if caps.Integration, err = tx.RetrieveIntegration(t.experiment.AvailableCapabilities.Integration); err != nil {
		return errors.Fmt("could not retrieve integration %s: %w", t.experiment.AvailableCapabilities.Integration, err)
	}

	for _, toolID := range t.experiment.AvailableCapabilities.Tools {
		var tool *models.MCPTool
		if tool, err = tx.RetrieveMCPTool(toolID); err != nil {
			return errors.Fmt("could not retrieve mcp tool %s: %w", toolID, err)
		}
		caps.AppendTool(tool)
	}

	for _, resourceID := range t.experiment.AvailableCapabilities.Resources {
		var resource *models.MCPResource
		if resource, err = tx.RetrieveMCPResource(resourceID); err != nil {
			return errors.Fmt("could not retrieve mcp resource %s: %w", resourceID, err)
		}
		caps.AppendResource(resource)
	}

	for _, promptID := range t.experiment.AvailableCapabilities.Prompts {
		var prompt *models.MCPPrompt
		if prompt, err = tx.RetrieveMCPPrompt(promptID); err != nil {
			return errors.Fmt("could not retrieve mcp prompt %s: %w", promptID, err)
		}
		caps.AppendPrompt(prompt)
	}

	t.experiment.SetAssociatedCapabilities(caps)

	return nil
}

// ############################################################################
// Aggregate Generations Task
// ############################################################################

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
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "flask.task.aggregate_generations",
		trace.WithAttributes(teltrace.UlidAttrs("run.id", t.RunID)...))
	defer func() { spanEnd("aggregate generations completed", err) }()

	t.Log().DebugContext(ctx, "aggregating generations for run")
	if t.tx, err = t.flask.store.Begin(ctx, store.WriteOpts); err != nil {
		return err
	}
	defer t.tx.Rollback()

	if t.run, err = t.tx.RetrieveRun(t.RunID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Run must have been deleted so do not retry this task anymore.
			return nil
		}

		// Probably a database error so retry the run
		t.Log().ErrorAttrs(ctx, "could not retrieve run from the database", slog.Any("err", err))
		return ErrRetryCheckAggregateGenerations
	}

	// Zero out the statistics fields to ensure correctness
	t.run.InputTokens = 0
	t.run.OutputTokens = 0
	t.run.TotalCost = 0.0
	t.run.EnergyCost = 0.0
	t.run.InferenceLatency = 0
	t.run.Completed = 0
	t.run.Failed = 0
	t.run.Canceled = 0

	// Fetch all generations for the run and aggregate their statistics
	// TODO: handle pagination if there are many generations
	var tasks []*models.RunTask
	if tasks, err = t.tx.ListRunTasks(t.run.ID); err != nil {
		t.Log().ErrorAttrs(ctx, "could not list run tasks for run", slog.Any("err", err))
		return ErrRetryCheckAggregateGenerations
	}

	for _, task := range tasks {
		switch task.Status {
		case enum.TaskStatusCompleted:
			t.run.Completed++
		case enum.TaskStatusFailed:
			t.run.Failed++
		case enum.TaskStatusCanceled:
			t.run.Canceled++
		}

		if !task.GenerationID.Valid {
			if task.Status == enum.TaskStatusCompleted {
				// There should have been a generation created for this task
				t.Log().ErrorAttrs(ctx, "run task marked completed but no generation found",
					slog.String("run_id", task.RunID.String()),
					slog.String("test_case_id", task.TestCaseID.String()),
				)
			}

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
			return ErrRetryCheckAggregateGenerations
		}

		t.run.InputTokens += generation.InputTokens
		t.run.OutputTokens += generation.OutputTokens
		t.run.TotalCost += generation.APICost
		t.run.EnergyCost += generation.EnergyCost
		t.run.InferenceLatency += generation.Latency
	}

	if err = t.tx.UpdateRun(t.run); err != nil {
		t.Log().ErrorAttrs(ctx, "could not update run with aggregated generation statistics", slog.Any("err", err))
		return ErrRetryCheckAggregateGenerations
	}

	if err = t.tx.Commit(); err != nil {
		t.Log().ErrorAttrs(ctx, "could not commit transaction", slog.Any("err", err))
		return ErrRetryCheckAggregateGenerations
	}

	t.Log().DebugContext(ctx, "completed aggregation of run statistics from generations")
	return nil
}

func (t *AggregateGenerationsTask) Log() *rlog.Logger {
	return rlog.With(slog.String("run_id", t.RunID.String()))
}
