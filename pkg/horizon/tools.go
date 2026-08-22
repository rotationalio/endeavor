package horizon

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/ulid"
)

// Performs a tool calling loop if tools are configured for this request, otherwise
// just does a single generation.
func inferenceWithTools(ctx context.Context, request *Request, runner Runner) (response *Response, usage Usage, err error) {
	// Configure tool loop.
	maxToolTurns := DefaultMaxToolTurns
	if conf, confErr := GetConfig(); confErr == nil {
		maxToolTurns = conf.MaxToolTurns
	}

	var capabilityProvider capabilities.Provider
	if capabilityRunner, ok := runner.(CapabilityRunner); ok {
		capabilityProvider = capabilityRunner.Capabilities()
	}

	if maxToolTurns == 0 || capabilityProvider == nil {
		// Tool calling is disabled if max turns is zero or if there is no
		// capability provider; just do a single generation.
		response, err := Generate(ctx, request, runner)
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

	tools, err := capabilityProvider.ListTools(ctx)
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
		response, generateErr := Generate(ctx, request, runner)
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

		if turn >= maxToolTurns {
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
				return nil, usage, callErr
			}

			usage.ToolCalls++
			started := time.Now()
			result, invokeErr := capabilityProvider.InvokeTool(ctx, toolCall)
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

// Adds one inference response's usage to the run total.
func accumulateInferenceUsage(total *Usage, current Usage) {
	total.InputTokens += current.InputTokens
	total.OutputTokens += current.OutputTokens
	total.TotalTokens += current.TotalTokens
	total.APICost += current.APICost
	total.EnergyCost += current.EnergyCost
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
		persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if err := recorder.RecordToolUsage(persistCtx, integrationID, usage); err != nil {
			slog.WarnContext(ctx, "could not record tool usage", "integration_id", integrationID, "error", err)
		}
	}
}
