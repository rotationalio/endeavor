package horizon_test

import (
	"errors"
	"iter"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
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
	config.Set(conftest.Config())
	t.Cleanup(config.Reset)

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
