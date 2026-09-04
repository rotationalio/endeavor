package horizon

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

// Performs a tool calling loop if tools are configured for this request, otherwise
// just does a single generation.
func inferenceWithTools(ctx context.Context, request *Request, runner Runner) (response *Response, usage Usage, err error) {
	maxToolTurns := maxToolTurns(request)

	var capabilityProvider capabilities.Provider
	if capabilityRunner, ok := runner.(CapabilityRunner); ok {
		capabilityProvider = capabilityRunner.Capabilities()
	}

	// Inference with tools tracing span.
	ctx, loopSpan, loopEnd := teltrace.StartSpan(ctx, tracer, "horizon.inference_with_tools", trace.WithAttributes(
		attribute.Int64("horizon.max_tool_turns", maxToolTurns),
		attribute.Bool("horizon.tool_loop.enabled", maxToolTurns > 0 && capabilityProvider != nil),
		attribute.Bool("horizon.capability_provider.available", capabilityProvider != nil),
	))
	defer func() {
		loopSpan.SetAttributes(
			attribute.Int64("horizon.inference.invocations", int64(usage.Invocations)),
			attribute.Int64("horizon.tool_calls", int64(usage.ToolCalls)),
			attribute.Int("horizon.tool_count", len(request.Tools)),
		)
		loopEnd("Horizon inference and tool loop completed", err)
	}()

	if maxToolTurns == 0 || capabilityProvider == nil {
		// Tool calling is disabled if max turns is zero or if there is no
		// capability provider; just do a single generation.
		response, err = inferenceTurn(ctx, request, runner, 0)
		usage.Invocations = 1
		if err != nil {
			return nil, usage, err
		}
		if response == nil {
			return nil, usage, errors.ErrNoModelOutput
		}
		accumulateInferenceUsage(&usage, response.Usage)
		return response, usage, nil
	}

	//--------------------------------------------------------------------------
	// Tool calling is enabled; prepare tools then perform looped calls until
	// max tool turns are reached or context is cancelled.
	//--------------------------------------------------------------------------

	toolUsage := make(map[ulid.ULID]ToolUsage)
	defer func() {
		// Persist each integration's accumulated tool usage after the tool loop
		// completes, even for terminal errors.
		for integrationID := range toolUsage {
			persistToolUsage(ctx, runner, integrationID, toolUsage[integrationID])
		}
	}()

	tools, err := listTools(ctx, capabilityProvider)
	if err != nil {
		return nil, Usage{}, err
	}

	request.Tools = append([]capabilities.ToolDefinition(nil), tools...)
	advertised := make(map[string]capabilities.ToolDefinition, len(tools))
	for _, tool := range tools {
		if tool.Name != "" {
			advertised[tool.Name] = tool
		}
	}

	for turn := 0; ; turn++ {
		// Check for context cancellation before each turn.
		if err := ctx.Err(); err != nil {
			return nil, usage, err
		}

		// Generate a response and accumulate usage.
		response, generateErr := inferenceTurn(ctx, request, runner, turn)
		usage.Invocations++
		if generateErr != nil {
			return nil, usage, generateErr
		}
		if response == nil {
			return nil, usage, errors.ErrNoModelOutput
		}
		accumulateInferenceUsage(&usage, response.Usage)

		// Add the assistant's response to the input.
		assistant := assistantTranscript(response)
		request.Input = append(request.Input, assistant)

		if len(response.ToolCalls) == 0 {
			// No tool calls are returned, we're done.
			return response, usage, nil
		}

		teltrace.AddSpanEvent(ctx, "horizon.inference.tool_calls",
			attribute.Int("horizon.turn", turn),
			attribute.Int("horizon.tool_call_count", len(response.ToolCalls)),
		)

		if int64(turn) >= maxToolTurns {
			// We've exceeded the max tool turns, return an error.
			return nil, usage, errors.ErrMaxToolTurns
		}

		// Validate and invoke each tool call.
		for _, tc := range response.ToolCalls {
			// Check for context cancellation before invoking each tool.
			if err := ctx.Err(); err != nil {
				return nil, usage, err
			}

			toolCall, definition, callErr := validateToolCall(tc, advertised)
			if callErr != nil {
				teltrace.AddSpanEvent(ctx, "horizon.capability.validation_failed",
					attribute.String("horizon.tool_name", tc.Name),
					attribute.String("horizon.call_id", tc.CallID),
				)
				return nil, usage, callErr
			}

			usage.ToolCalls++
			started := time.Now()
			result, invokeErr := invokeTool(ctx, capabilityProvider, toolCall)
			latency := time.Since(started)
			accumulateToolUsage(toolUsage, toolCall.IntegrationID, invokeErr != nil || result.IsError, latency)

			if result.CallID == "" {
				// Keep track of the CallID if the tool didn't.
				result.CallID = toolCall.CallID
			}

			if invokeErr != nil {
				// Return the tool error to the model in the next inference request.
				result = capabilities.ToolResult{
					CallID:  toolCall.CallID,
					IsError: true,
					Content: []capabilities.Content{{Type: "text", Text: invokeErr.Error()}},
				}
			}

			// Add the tool transcript to the input for the next inference request.
			request.Input = append(request.Input, toolTranscript(toolCall, definition, result))
		}
	}
}

// Executes [Generate] in a child span of the tool loop.
func inferenceTurn(ctx context.Context, request *Request, runner Runner, turn int) (response *Response, err error) {
	ctx, span, end := teltrace.StartSpan(ctx, tracer, "horizon.inference", trace.WithAttributes(
		attribute.Int("horizon.turn", turn),
		attribute.String("horizon.model", request.Model),
	))
	defer func() {
		if response != nil {
			span.SetAttributes(attribute.Int("horizon.tool_call_count", len(response.ToolCalls)))
		}
		end("Horizon inference completed", err)
	}()

	return Generate(ctx, request, runner)
}

// Executes [provider.ListTools] in a child span.
func listTools(ctx context.Context, provider capabilities.Provider) (tools []capabilities.ToolDefinition, err error) {
	ctx, span, end := teltrace.StartSpan(ctx, tracer, "horizon.capability.list_tools")
	defer func() {
		span.SetAttributes(attribute.Int("horizon.tool_count", len(tools)))
		end("Horizon capability tools listed", err)
	}()

	return provider.ListTools(ctx)
}

// Executes [provider.InvokeTool] in a child span.
func invokeTool(ctx context.Context, provider capabilities.Provider, call capabilities.ToolCall) (result capabilities.ToolResult, err error) {
	ctx, span, end := teltrace.StartSpan(ctx, tracer, "horizon.capability.invoke", trace.WithAttributes(
		attribute.String("horizon.tool_name", call.Name),
		attribute.String("horizon.call_id", call.CallID),
		attribute.String("horizon.tool_id", call.ToolID.String()),
		attribute.String("horizon.integration_id", call.IntegrationID.String()),
	))
	defer func() {
		span.SetAttributes(attribute.Bool("horizon.tool_error", err != nil || result.IsError))
		end("Horizon capability tool invoked", err)
	}()

	return provider.InvokeTool(ctx, call)
}

// Adds one inference response's usage to the run total.
func accumulateInferenceUsage(total *Usage, current Usage) {
	total.InputTokens += current.InputTokens
	total.OutputTokens += current.OutputTokens
	total.TotalTokens += current.TotalTokens
	total.APICost += current.APICost
	total.EnergyCost += current.EnergyCost
}

// Return the configured number of tool turns. The tool turns on the request takes
// precedence, followed by the configured or default value.
func maxToolTurns(request *Request) int64 {
	if maxTurns, ok := request.Params.MaxToolTurns(); ok {
		return maxTurns
	}
	if conf, confErr := GetConfig(); confErr == nil {
		return conf.MaxToolTurns
	}
	return DefaultMaxToolTurns
}

// Checks the model call against the advertised tool snapshot and attaches the
// persisted integration identity.
func validateToolCall(call capabilities.ToolCall, advertised map[string]capabilities.ToolDefinition) (capabilities.ToolCall, capabilities.ToolDefinition, error) {
	if call.CallID == "" {
		return call, capabilities.ToolDefinition{}, errors.ErrToolCallIDRequired
	}

	definition, ok := advertised[call.Name]
	if !ok {
		return call, capabilities.ToolDefinition{}, errors.ErrToolNotAdvertised
	}

	if !json.Valid(call.Arguments) {
		return call, definition, errors.ErrToolCallInvalid
	}

	call.ToolID = definition.ToolID
	call.IntegrationID = definition.IntegrationID

	return call, definition, nil
}

// Converts an inference response into assistant history for the next model turn.
func assistantTranscript(response *Response) Message {
	var content strings.Builder
	for _, output := range response.Output {
		if output.Role == RoleAssistant {
			content.WriteString(output.Content)
		}
	}
	return Message{
		Role:      RoleAssistant,
		Content:   content.String(),
		ToolCalls: append([]capabilities.ToolCall(nil), response.ToolCalls...),
	}
}

// Converts a tool call result into model-visible tool history.
func toolTranscript(call capabilities.ToolCall, definition capabilities.ToolDefinition, result capabilities.ToolResult) Message {
	var content strings.Builder

	// Consolidate result content items.
	for _, item := range result.Content {
		if item.Text != "" {
			if content.Len() > 0 {
				content.WriteByte('\n')
			}
			content.WriteString(item.Text)
		}
		// TODO: deal with the content if there is non-text data
	}

	// If no text content was found, fall back to structured content.
	if content.Len() == 0 {
		if structured, ok := result.Metadata["structuredContent"]; ok {
			if data, err := json.Marshal(structured); err == nil {
				content.Write(data)
			}
		}
	}

	if content.Len() == 0 {
		fmt.Fprintf(&content, "tool %s returned no content", definition.Name)
	}

	return Message{
		Role:        RoleTool,
		Content:     content.String(),
		ToolResults: []capabilities.ToolResult{result},
		ToolCalls:   []capabilities.ToolCall{call},
	}
}

// Accumulates one completed tool call invocation by integration.
func accumulateToolUsage(usage map[ulid.ULID]ToolUsage, integrationID ulid.ULID, isError bool, latency time.Duration) {
	current := usage[integrationID]
	current.Invocations++
	if isError {
		current.Errors++
	}
	current.Latencies = append(current.Latencies, latency)
	usage[integrationID] = current
}

// Persists one integration usage update if the runner supports tool usage recording.
func persistToolUsage(ctx context.Context, runner Runner, integrationID ulid.ULID, usage ToolUsage) {
	if recorder, ok := runner.(ToolUsageRecorder); ok {
		ctx, _, end := teltrace.StartSpan(ctx, tracer, "horizon.capability.record_usage", trace.WithAttributes(
			attribute.String("horizon.integration_id", integrationID.String()),
			attribute.Int64("horizon.tool_invocations", int64(usage.Invocations)),
			attribute.Int64("horizon.tool_errors", int64(usage.Errors)),
		))
		persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		recordErr := recorder.RecordToolUsage(persistCtx, integrationID, usage)
		end("Horizon capability usage recorded", recordErr)
		if recordErr != nil {
			slog.WarnContext(ctx, "could not record tool usage", "integration_id", integrationID, "error", recordErr)
		}
	}
}
