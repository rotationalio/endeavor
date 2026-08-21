package horizon_test

import (
	"errors"
	"iter"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/ulid"
)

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

// Ensures a runner can expose a request-scoped provider without changing the
// required Horizon runner interface.
func TestCapabilityRunnerContract(t *testing.T) {
	t.Skip("TODO: verify the optional capability runner contract")
}

// Ensures model usage represents every inference attempt and its failures.
func TestInferenceUsageAccountingContract(t *testing.T) {
	t.Skip("TODO: verify per-turn inference usage counters")
}

// Ensures tool calls and tool failures are counted independently of inference
// attempts.
func TestToolUsageAccountingContract(t *testing.T) {
	t.Skip("TODO: verify tool-call and tool-error counters")
}

// Ensures assistant tool calls and tool results retain their call identifiers
// across the provider-neutral transcript.
func TestToolTranscriptContract(t *testing.T) {
	t.Skip("TODO: verify provider-neutral tool transcript fields")
}

// Ensures only the final response without tool calls becomes generation output.
func TestFinalToolLoopOutputContract(t *testing.T) {
	t.Skip("TODO: verify final output selection and intermediate tracing")
}

// Ensures runners without capabilities preserve the existing single-pass
// execution behavior.
func TestOrdinaryRunnerSinglePass(t *testing.T) {
	t.Skip("TODO: verify ordinary runners remain single-pass")
}

// Ensures the provider's selected tool definitions are advertised once before
// model inference begins.
func TestToolDefinitionsAdvertisedOnce(t *testing.T) {
	t.Skip("TODO: verify tool advertisement and discovery count")
}

// Ensures multiple model and tool turns preserve accumulated usage and output.
func TestMultipleToolTurns(t *testing.T) {
	t.Skip("TODO: verify bounded multi-turn execution")
}

// Ensures integration and tool identifiers come from advertised definitions
// instead of model-supplied metadata.
func TestToolCallMetadataEnrichment(t *testing.T) {
	t.Skip("TODO: verify tool call metadata enrichment")
}

// Ensures malformed, missing, and unadvertised calls are rejected before any
// remote capability invocation.
func TestInvalidToolCallRejection(t *testing.T) {
	t.Skip("TODO: verify tool call validation")
}

// Ensures remote tool errors are returned to the model as observable results.
func TestToolErrorContinuation(t *testing.T) {
	t.Skip("TODO: verify recoverable tool errors continue the loop")
}

// Ensures context cancellation stops both inference and capability execution.
func TestToolLoopCancellation(t *testing.T) {
	t.Skip("TODO: verify cancellation propagation")
}

// Ensures a model that never reaches a final response is stopped at the
// configured maximum turn count.
func TestToolTurnLimit(t *testing.T) {
	t.Skip("TODO: verify maximum tool-turn enforcement")
}

// Ensures a failure to record integration usage does not fail a valid model
// and capability exchange.
func TestCapabilityUsageRecorderFailure(t *testing.T) {
	t.Skip("TODO: verify recorder failures are non-fatal")
}
