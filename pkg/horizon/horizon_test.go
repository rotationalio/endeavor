package horizon_test

import (
	"context"
	"errors"
	"iter"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	herrs "go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/ulid"
)

// Verifies agents and tasks move through the importer/exporter boundary and stop
// immediately when either side reports an error.
func TestTransfer(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		src := &mock.Exporter{}
		dst := &mock.Importer{}

		require.NoError(t, horizon.Transfer(src, dst))

		// Err should have been called on the source.
		src.AssertCalled(t, mock.Err, 1)

		// Close should not have been called.
		src.AssertCalled(t, mock.Close, 0)

		// Agents should have been called once.
		src.AssertCalled(t, mock.Agents, 1)

		// Tasks should have been called once.
		src.AssertCalled(t, mock.Tasks, 1)

		// No methods on dst should have been called.
		dst.AssertNotCalled(t, mock.Close)
		dst.AssertNotCalled(t, mock.Agent)
		dst.AssertNotCalled(t, mock.Task)
	})

	t.Run("Values", func(t *testing.T) {
		src := &mock.Exporter{
			OnAgents: func() iter.Seq[*horizon.Agent] {
				return func(yield func(*horizon.Agent) bool) {
					for i := 0; i < 8; i++ {
						if !yield(&horizon.Agent{ID: ulid.Make()}) {
							return
						}
					}
				}
			},
			OnTasks: func() iter.Seq[*horizon.Task] {
				return func(yield func(*horizon.Task) bool) {
					for i := 0; i < 16; i++ {
						if !yield(&horizon.Task{ID: ulid.Make()}) {
							return
						}
					}
				}
			},
		}

		dst := &mock.Importer{}

		// No errors should be returned on transfer.
		require.NoError(t, horizon.Transfer(src, dst))

		// All source methods should have been called once _except_ close.
		src.AssertNotCalled(t, mock.Close)
		src.AssertCalled(t, mock.Agents, 1)
		src.AssertCalled(t, mock.Tasks, 1)
		src.AssertCalled(t, mock.Err, 1)

		// All destination methods should have been called multiple times _except close.
		dst.AssertNotCalled(t, mock.Close)
		dst.AssertCalled(t, mock.Agent, 8)
		dst.AssertCalled(t, mock.Task, 16)
	})

	t.Run("Errors", func(t *testing.T) {
		t.Run("Source", func(t *testing.T) {
			src := &mock.Exporter{
				OnErr: func() error {
					return errors.New("source error")
				},
			}

			dst := &mock.Importer{}

			require.EqualError(t, horizon.Transfer(src, dst), "source error")

			// All source methods should have been called once _except_ close.
			src.AssertNotCalled(t, mock.Close)
			src.AssertCalled(t, mock.Agents, 1)
			src.AssertCalled(t, mock.Tasks, 1)
			src.AssertCalled(t, mock.Err, 1)

			// No methods on dst should have been called.
			dst.AssertNotCalled(t, mock.Close)
			dst.AssertNotCalled(t, mock.Agent)
			dst.AssertNotCalled(t, mock.Task)
		})

		t.Run("Agent", func(t *testing.T) {
			src := &mock.Exporter{
				OnAgents: func() iter.Seq[*horizon.Agent] {
					return func(yield func(*horizon.Agent) bool) {
						if !yield(&horizon.Agent{ID: ulid.Make()}) {
							return
						}
					}
				},
				OnTasks: func() iter.Seq[*horizon.Task] {
					return func(yield func(*horizon.Task) bool) {
						if !yield(&horizon.Task{ID: ulid.Make()}) {
							return
						}
					}
				},
			}
			dst := &mock.Importer{
				OnAgent: func(...*horizon.Agent) error {
					return errors.New("agent error")
				},
			}

			require.EqualError(t, horizon.Transfer(src, dst), "agent error")

			// Only agents should have been called because of the dst error.
			src.AssertNotCalled(t, mock.Close)
			src.AssertCalled(t, mock.Agents, 1)
			src.AssertCalled(t, mock.Tasks, 0)
			src.AssertCalled(t, mock.Err, 0)

			// No methods on dst should have been called _except_ agent (once).
			dst.AssertNotCalled(t, mock.Close)
			dst.AssertCalled(t, mock.Agent, 1)
			dst.AssertCalled(t, mock.Task, 0)
		})

		t.Run("Task", func(t *testing.T) {
			src := &mock.Exporter{
				OnAgents: func() iter.Seq[*horizon.Agent] {
					return func(yield func(*horizon.Agent) bool) {
						if !yield(&horizon.Agent{ID: ulid.Make()}) {
							return
						}
					}
				},
				OnTasks: func() iter.Seq[*horizon.Task] {
					return func(yield func(*horizon.Task) bool) {
						if !yield(&horizon.Task{ID: ulid.Make()}) {
							return
						}
					}
				},
			}
			dst := &mock.Importer{
				OnTask: func(...*horizon.Task) error {
					return errors.New("task error")
				},
			}

			require.EqualError(t, horizon.Transfer(src, dst), "task error")

			// Close and Err should not have been called because of the dst error.
			src.AssertNotCalled(t, mock.Close)
			src.AssertCalled(t, mock.Agents, 1)
			src.AssertCalled(t, mock.Tasks, 1)
			src.AssertCalled(t, mock.Err, 0)

			// All methods on dst should have been called _except_ close.
			dst.AssertNotCalled(t, mock.Close)
			dst.AssertCalled(t, mock.Agent, 1)
			dst.AssertCalled(t, mock.Task, 1)
		})
	})
}

// Verifies prompts are rendered in their declared order.
func TestRender(t *testing.T) {
	t.Run("Sorted", func(t *testing.T) {
		// This is the happy path test that ensures prompts are rendered correctly
		// and returned sorted by the prompt index rather than the order of the prompts.
		prompts := horizon.Prompts{
			{Index: 1, Role: horizon.RoleUser, Template: "{{ .user }} prompt", Renderer: render.Go},
			{Index: 2, Role: horizon.RoleAssistant, Template: "{{ .assistant }} prompt", Renderer: render.Go},
			{Index: 0, Role: horizon.RoleSystem, Template: "{{ .system }} prompt", Renderer: render.Go},
		}

		messages, err := horizon.Render(prompts, map[string]any{
			"user":      "sammie",
			"assistant": "benny",
			"system":    "frankie",
		})

		require.NoError(t, err)
		require.Equal(t, []horizon.Message{
			{Role: horizon.RoleSystem, Content: "frankie prompt"},
			{Role: horizon.RoleUser, Content: "sammie prompt"},
			{Role: horizon.RoleAssistant, Content: "benny prompt"},
		}, messages)
	})
}

// Verifies an optional capability provider is discovered once and its tool
// definitions are advertised to inference.
func TestCapabilityRunnerContract(t *testing.T) {
	// Set up a runner with one advertised tool and one ordinary model response.
	provider := &testCapabilityProvider{tools: []capabilities.ToolDefinition{{Name: "lookup"}}}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{{
		Model:  "test-model",
		Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "done"}},
	}}}

	// Execute the task; the provider should be consulted before generation.
	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// Assert the response and the exact tool advertisement observed by the runner.
	require.NoError(t, err)
	require.Equal(t, "done", result.Output)
	require.Equal(t, 1, provider.listCalls)
	require.Len(t, runner.requests[0].Tools, 1)
}

// Verifies one model invocation preserves its token usage in the final Horizon
// result.
func TestInferenceUsageAccounting(t *testing.T) {
	runner := &testLoopRunner{responses: []*horizon.Response{
		{
			Model:  "test-model",
			Usage:  horizon.Usage{InputTokens: 2, OutputTokens: 3, TotalTokens: 5},
			Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "done"}}},
	}}

	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	require.NoError(t, err)
	require.Equal(t, uint64(1), result.Usage.Invocations)
	require.Equal(t, int64(2), result.Usage.InputTokens)
	require.Equal(t, int64(3), result.Usage.OutputTokens)
}

// Verifies a tool failure is returned to the model and recorded as an integration
// capability error.
func TestToolUsageAccounting(t *testing.T) {
	// Set up a provider whose tool returns an MCP-level error, followed by a
	// model response that can continue after seeing that error.
	provider := &testCapabilityProvider{
		tools:   []capabilities.ToolDefinition{{IntegrationID: ulid.Make(), Name: "lookup"}},
		results: []capabilities.ToolResult{{IsError: true, Content: []capabilities.Content{{Type: "text", Text: "unavailable"}}}},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}}},
		{Model: "test-model", Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "fallback"}}},
	}}

	// Execute both the tool turn and the continuation inference turn.
	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// Assert inference/tool counts and the single batched integration update.
	require.NoError(t, err)
	require.Equal(t, uint64(2), result.Usage.Invocations)
	require.Equal(t, uint64(1), result.Usage.ToolCalls)
	require.Len(t, runner.recorded, 1)
	require.Equal(t, uint64(1), runner.recorded[0].Errors)
}

// A zero max-turn setting skips tool handling, even with a provider.
func TestOrdinaryRunnerSinglePass(t *testing.T) {
	t.Cleanup(horizon.ResetConfig)
	require.NoError(t, horizon.SetConfig(horizon.Config{RendererCacheSize: 1, MaxToolTurns: 0}))

	provider := &testCapabilityProvider{
		tools: []capabilities.ToolDefinition{{IntegrationID: ulid.Make(), Name: "lookup"}},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{
			Model:  "test-model",
			Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "done"}},
			ToolCalls: []capabilities.ToolCall{{
				CallID:    "ignored",
				Name:      "lookup",
				Arguments: []byte(`{}`),
			}},
		},
	}}

	_, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)
	require.NoError(t, err)
	require.Len(t, runner.requests, 1)
	require.Zero(t, provider.listCalls)
	require.Zero(t, provider.calls)
}

// A response without output should still record a generation failure.
func TestNoModelOutputRecordsGenerationFailure(t *testing.T) {
	runner := &testLoopRunner{responses: []*horizon.Response{{
		Model: "test-model",
		Usage: horizon.Usage{
			InputTokens:  2,
			OutputTokens: 3,
			TotalTokens:  5,
		},
	}}}

	_, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	require.ErrorIs(t, err, herrs.ErrNoModelOutput)
	require.Len(t, runner.failures, 1)
	require.ErrorIs(t, runner.failures[0], herrs.ErrNoModelOutput)
	require.Equal(t, uint64(1), runner.failureUse[0].Invocations)
	require.Equal(t, int64(2), runner.failureUse[0].InputTokens)
	require.Equal(t, int64(3), runner.failureUse[0].OutputTokens)
}

// Return the original error when recording the failure does not work.
func TestGenerationFailureRecorderErrorDoesNotReplaceError(t *testing.T) {
	runner := &testLoopRunner{
		failureRecorderErr: errors.New("recording failed"),
		responses: []*horizon.Response{{
			Model: "test-model",
		}},
	}

	_, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	require.Same(t, herrs.ErrNoModelOutput, err)
	require.Len(t, runner.failures, 1)
}

// Verifies inference usage and transcript messages are accumulated across a
// model/tool/model exchange.
func TestMultipleToolTurns(t *testing.T) {
	t.Cleanup(horizon.ResetConfig)
	require.NoError(t, horizon.SetConfig(horizon.Config{RendererCacheSize: 1, MaxToolTurns: 2}))

	// Set up one integration-backed tool and two model responses: a tool request
	// followed by the final answer.
	integrationID := ulid.Make()
	toolID := ulid.Make()
	provider := &testCapabilityProvider{
		tools:   []capabilities.ToolDefinition{{ToolID: toolID, IntegrationID: integrationID, Name: "lookup"}},
		results: []capabilities.ToolResult{{Content: []capabilities.Content{{Type: "text", Text: "42"}}}},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", Usage: horizon.Usage{InputTokens: 1, OutputTokens: 2, TotalTokens: 3}, Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "checking"}}, ToolCalls: []capabilities.ToolCall{{CallID: "call-1", IntegrationID: ulid.Make(), Name: "lookup", Arguments: []byte(`{"key":"value"}`)}}},
		{Model: "test-model", Usage: horizon.Usage{InputTokens: 4, OutputTokens: 5, TotalTokens: 9}, Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "42"}}},
	}}

	// Execute the complete multi-turn exchange.
	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// Assert accumulated usage and verify the second request contains the
	// assistant tool call followed by its result.
	require.NoError(t, err)
	require.Equal(t, "42", result.Output)
	require.Equal(t, uint64(2), result.Usage.Invocations)
	require.Equal(t, uint64(1), result.Usage.ToolCalls)
	require.Equal(t, int64(5), result.Usage.InputTokens)
	require.Equal(t, int64(7), result.Usage.OutputTokens)
	require.Len(t, runner.requests, 2)
	require.Equal(t, integrationID, provider.calls[0].IntegrationID)
	require.Equal(t, toolID, provider.calls[0].ToolID)
	require.Equal(t, "checking", runner.requests[1].Input[0].Content)
	require.Equal(t, "42", runner.requests[1].Input[1].Content)
	require.Equal(t, "call-1", runner.requests[1].Input[1].ToolResults[0].CallID)
	require.Len(t, runner.requests[0].Tools, 1)
	require.Len(t, runner.requests[1].Tools, 1)
}

// Two configured tool turns should both run.
func TestToolTurnLimitAllowsConfiguredTurns(t *testing.T) {
	t.Cleanup(horizon.ResetConfig)
	require.NoError(t, horizon.SetConfig(horizon.Config{RendererCacheSize: 1, MaxToolTurns: 2}))

	integrationID := ulid.Make()
	provider := &testCapabilityProvider{
		tools: []capabilities.ToolDefinition{{IntegrationID: integrationID, Name: "lookup"}},
		results: []capabilities.ToolResult{
			{Content: []capabilities.Content{{Type: "text", Text: "first"}}},
			{Content: []capabilities.Content{{Type: "text", Text: "second"}}},
		},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}}},
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-2", Name: "lookup", Arguments: []byte(`{}`)}}},
		{Model: "test-model", Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "done"}}},
	}}

	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	require.NoError(t, err)
	require.Equal(t, "done", result.Output)
	require.Equal(t, uint64(3), result.Usage.Invocations)
	require.Equal(t, uint64(2), result.Usage.ToolCalls)
	require.Len(t, provider.calls, 2)
	require.Len(t, runner.recorded, 1)
	require.Equal(t, uint64(2), runner.recorded[0].Invocations)
}

// Verifies calls for different integrations are persisted as separate usage
// updates after the loop.
func TestCapabilityUsageBatchesByIntegration(t *testing.T) {
	// Set up two tools belonging to different integrations. The second tool
	// returns an error so both invocation and error aggregation are exercised.
	integrationA := ulid.Make()
	integrationB := ulid.Make()
	provider := &testCapabilityProvider{
		tools: []capabilities.ToolDefinition{
			{IntegrationID: integrationA, Name: "search"},
			{IntegrationID: integrationB, Name: "create"},
		},
		results: []capabilities.ToolResult{
			{Content: []capabilities.Content{{Type: "text", Text: "found"}}},
			{IsError: true, Content: []capabilities.Content{{Type: "text", Text: "rejected"}}},
		},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{
			Model: "test-model",
			ToolCalls: []capabilities.ToolCall{
				{CallID: "call-search", Name: "search", Arguments: []byte(`{}`)},
				{CallID: "call-create", Name: "create", Arguments: []byte(`{}`)},
			},
		},
		{Model: "test-model", Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "done"}}},
	}}

	// Execute both tool calls in one model turn and then finish the task.
	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// Assert total generation tool calls and one per-integration usage flush with
	// one latency sample for each executed call.
	require.NoError(t, err)
	require.Equal(t, uint64(2), result.Usage.ToolCalls)
	require.Len(t, runner.recorded, 2)
	recorded := make(map[ulid.ULID]horizon.ToolUsage, len(runner.recorded))
	for i, usage := range runner.recorded {
		recorded[runner.recordedIDs[i]] = usage
	}
	require.Equal(t, uint64(1), recorded[integrationA].Invocations)
	require.Zero(t, recorded[integrationA].Errors)
	require.Len(t, recorded[integrationA].Latencies, 1)
	require.Equal(t, uint64(1), recorded[integrationB].Invocations)
	require.Equal(t, uint64(1), recorded[integrationB].Errors)
	require.Len(t, recorded[integrationB].Latencies, 1)
}

// Verifies an unadvertised model call is rejected without invoking a provider
// or recording integration usage.
func TestInvalidToolCallRejection(t *testing.T) {
	// Advertise one tool but have the scripted model request a different name.
	provider := &testCapabilityProvider{tools: []capabilities.ToolDefinition{{Name: "lookup"}}}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "unknown", Arguments: []byte(`{}`)}}},
	}}

	// Execute the request and verify validation fails before provider invocation.
	_, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// The terminal failure should retain the inference invocation count.
	require.ErrorIs(t, err, herrs.ErrToolNotAdvertised)
	require.Empty(t, provider.calls)
	require.Len(t, runner.failures, 1)
	require.Equal(t, uint64(1), runner.failureUse[0].Invocations)
}

// Bad tool calls should fail before the provider is called.
func TestMalformedToolCallRejection(t *testing.T) {
	tests := []struct {
		name string
		call capabilities.ToolCall
		want error
	}{
		{
			name: "missing call ID",
			call: capabilities.ToolCall{Name: "lookup", Arguments: []byte(`{}`)},
			want: herrs.ErrToolCallIDRequired,
		},
		{
			name: "invalid arguments",
			call: capabilities.ToolCall{CallID: "call-1", Name: "lookup", Arguments: []byte(`{"value"`)},
			want: herrs.ErrToolCallInvalid,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			provider := &testCapabilityProvider{
				tools: []capabilities.ToolDefinition{{IntegrationID: ulid.Make(), Name: "lookup"}},
			}
			runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
				{Model: "test-model", ToolCalls: []capabilities.ToolCall{test.call}},
			}}

			_, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

			require.ErrorIs(t, err, test.want)
			require.Empty(t, provider.calls)
			require.Len(t, runner.failures, 1)
		})
	}
}

// A tool error should be sent back to the model so it can recover.
func TestToolProviderErrorContinuation(t *testing.T) {
	integrationID := ulid.Make()
	provider := &testCapabilityProvider{
		tools:     []capabilities.ToolDefinition{{IntegrationID: integrationID, Name: "lookup"}},
		invokeErr: errors.New("tool unavailable"),
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}}},
		{Model: "test-model", Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "recovered"}}},
	}}

	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	require.NoError(t, err)
	require.Equal(t, "recovered", result.Output)
	require.Len(t, provider.calls, 1)
	require.Len(t, runner.recorded, 1)
	require.Equal(t, uint64(1), runner.recorded[0].Errors)
	require.Equal(t, "tool unavailable", runner.requests[1].Input[1].Content)
	require.Equal(t, "call-1", runner.requests[1].Input[1].ToolResults[0].CallID)
}

// Verifies an unbounded model/tool exchange stops at the configured limit while
// flushing already-executed capability usage.
func TestToolTurnLimit(t *testing.T) {
	t.Cleanup(horizon.ResetConfig)
	require.NoError(t, horizon.SetConfig(horizon.Config{RendererCacheSize: 1, MaxToolTurns: 1}))

	// Script two tool-requesting responses so the second request exceeds the
	// configured one-turn limit.
	integrationID := ulid.Make()
	provider := &testCapabilityProvider{
		tools:   []capabilities.ToolDefinition{{IntegrationID: integrationID, Name: "lookup"}},
		results: []capabilities.ToolResult{{Content: []capabilities.Content{{Type: "text", Text: "again"}}}},
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}}},
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-2", Name: "lookup", Arguments: []byte(`{}`)}}},
	}}

	// Execute until the loop rejects the second tool turn.
	_, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// Confirm only the permitted call ran and its usage was flushed before the
	// terminal loop error was returned.
	require.ErrorIs(t, err, herrs.ErrMaxToolTurns)
	require.Len(t, provider.calls, 1)
	require.Len(t, runner.failures, 1)
	require.Equal(t, uint64(1), runner.failureUse[0].ToolCalls)
	require.Len(t, runner.recorded, 1)
	require.Equal(t, integrationID, runner.recordedIDs[0])
}

// Verifies usage persistence failures do not fail an otherwise successful model
// and capability exchange.
func TestCapabilityUsageRecorderFailure(t *testing.T) {
	// Configure a successful tool exchange and make only the usage recorder fail.
	provider := &testCapabilityProvider{
		tools:   []capabilities.ToolDefinition{{Name: "lookup"}},
		results: []capabilities.ToolResult{{Content: []capabilities.Content{{Type: "text", Text: "ok"}}}},
	}
	runner := &testLoopRunner{
		provider:    provider,
		recorderErr: errors.New("recorder unavailable"),
		responses: []*horizon.Response{
			{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}}},
			{Model: "test-model", Output: []horizon.Output{{Role: horizon.RoleAssistant, Content: "done"}}},
		},
	}

	// Execute the exchange; recording is deferred until the loop completes.
	result, err := horizon.Run(context.Background(), &horizon.Input{}, testTask(), runner)

	// A recorder failure is logged and does not replace the successful result.
	require.NoError(t, err)
	require.Equal(t, "done", result.Output)
}

// Usage should still be recorded after cancellation during a tool call.
func TestToolLoopCancellationUsesPersistenceContext(t *testing.T) {
	t.Cleanup(horizon.ResetConfig)
	require.NoError(t, horizon.SetConfig(horizon.Config{RendererCacheSize: 1, MaxToolTurns: 1}))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	integrationID := ulid.Make()
	provider := &testCapabilityProvider{
		tools:   []capabilities.ToolDefinition{{IntegrationID: integrationID, Name: "lookup"}},
		results: []capabilities.ToolResult{{Content: []capabilities.Content{{Type: "text", Text: "ok"}}}},
		cancel:  cancel,
	}
	runner := &testLoopRunner{provider: provider, responses: []*horizon.Response{
		{Model: "test-model", ToolCalls: []capabilities.ToolCall{{CallID: "call-1", Name: "lookup", Arguments: []byte(`{}`)}}},
	}}

	_, err := horizon.Run(ctx, &horizon.Input{}, testTask(), runner)

	require.ErrorIs(t, err, context.Canceled)
	require.Len(t, runner.recorded, 1)
	require.Nil(t, runner.recordedContextErr[0])
	require.NotZero(t, runner.recordedDeadline)
	require.Nil(t, runner.failureContextErr)
	require.NotZero(t, runner.failureDeadline)
	require.Len(t, runner.failures, 1)
	require.ErrorIs(t, runner.failures[0], context.Canceled)
	require.Equal(t, uint64(1), runner.recorded[0].Invocations)
	require.Equal(t, uint64(1), runner.failureUse[0].Invocations)
	require.Equal(t, uint64(1), runner.failureUse[0].ToolCalls)
}

//=======================
// Helpers
//=======================

// testLoopRunner supplies scripted model responses and captures Horizon
// requests, capability usage, and terminal failures.
type testLoopRunner struct {
	provider           capabilities.Provider
	responses          []*horizon.Response
	requests           []*horizon.Request
	recorded           []horizon.ToolUsage
	recordedIDs        []ulid.ULID
	recordedContextErr []error
	recordedDeadline   time.Time
	failures           []error
	failureUse         []horizon.Usage
	failureContextErr  error
	failureDeadline    time.Time
	recorderErr        error
	failureRecorderErr error
}

// Prepare implements the runner setup hook for scripted tests.
func (r *testLoopRunner) Prepare(context.Context, *horizon.Task) error { return nil }

// Generate records a request and returns the next scripted response.
func (r *testLoopRunner) Generate(_ context.Context, request *horizon.Request) (*horizon.Response, error) {
	r.requests = append(r.requests, cloneRequest(request))
	response := r.responses[0]
	r.responses = r.responses[1:]
	return response, nil
}

// Finalize implements the runner completion hook for scripted tests.
func (r *testLoopRunner) Finalize(context.Context, *horizon.Result) error { return nil }

// Capabilities returns the scripted capability provider.
func (r *testLoopRunner) Capabilities() capabilities.Provider { return r.provider }

// RecordToolUsage captures one per-integration usage flush.
func (r *testLoopRunner) RecordToolUsage(ctx context.Context, integrationID ulid.ULID, usage horizon.ToolUsage) error {
	r.recorded = append(r.recorded, usage)
	r.recordedIDs = append(r.recordedIDs, integrationID)
	r.recordedContextErr = append(r.recordedContextErr, ctx.Err())
	if deadline, ok := ctx.Deadline(); ok {
		r.recordedDeadline = deadline
	}
	return r.recorderErr
}

// RecordGenerationFailure captures usage passed to the terminal failure hook.
func (r *testLoopRunner) RecordGenerationFailure(ctx context.Context, _ *horizon.Request, usage horizon.Usage, err error) error {
	r.failures = append(r.failures, err)
	r.failureUse = append(r.failureUse, usage)
	r.failureContextErr = ctx.Err()
	if deadline, ok := ctx.Deadline(); ok {
		r.failureDeadline = deadline
	}
	return r.failureRecorderErr
}

// testCapabilityProvider returns scripted tool definitions and results.
type testCapabilityProvider struct {
	tools     []capabilities.ToolDefinition
	results   []capabilities.ToolResult
	calls     []capabilities.ToolCall
	listCalls int
	cancel    context.CancelFunc
	invokeErr error
}

// ListTools returns the tools configured for the test.
func (p *testCapabilityProvider) ListTools(context.Context) ([]capabilities.ToolDefinition, error) {
	p.listCalls++
	return p.tools, nil
}

// InvokeTool records a call and returns its next scripted result.
func (p *testCapabilityProvider) InvokeTool(_ context.Context, call capabilities.ToolCall) (capabilities.ToolResult, error) {
	p.calls = append(p.calls, call)
	if p.cancel != nil {
		p.cancel()
	}
	if p.invokeErr != nil {
		return capabilities.ToolResult{}, p.invokeErr
	}
	result := p.results[0]
	p.results = p.results[1:]
	return result, nil
}

// testTask returns the minimal valid text task used by loop tests.
func testTask() *horizon.Task {
	return &horizon.Task{
		Modalities: &horizon.Modalities{},
		Model:      horizon.Model{Slug: "test-model"},
		Output:     &horizon.Schema{MimeType: media.TextPlain},
	}
}

// cloneRequest copies the request slices needed for stable test assertions.
func cloneRequest(request *horizon.Request) *horizon.Request {
	out := *request
	out.Input = append([]horizon.Message(nil), request.Input...)
	out.Tools = append([]capabilities.ToolDefinition(nil), request.Tools...)
	return &out
}
