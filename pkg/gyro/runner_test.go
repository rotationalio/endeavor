package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// Finalize saves inference failures in the generation, but only returns errors
// from saving or recording usage. Horizon already returns the inference failure.
func TestRunnerFinalizeReturnsOnlyPersistenceErrors(t *testing.T) {
	executionErr := errors.New("inference failed")
	usageErr := errors.New("usage recording failed")
	persistErr := errors.New("generation insert failed")
	mcpErr := errors.New("MCP accounting failed")

	for _, test := range []struct {
		name       string
		usageErr   error
		persistErr error
		mcpErr     error
	}{
		{name: "execution failure only"},
		{name: "execution and accounting failures", usageErr: usageErr},
		{name: "generation failure still flushes MCP usage", persistErr: persistErr},
		{name: "both accounting failures are returned", usageErr: usageErr, mcpErr: mcpErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			backend.OnCreateGeneration = func(*models.Generation) (sql.Result, error) {
				return nil, test.persistErr
			}
			backend.OnRecordUsage = func(*models.Generation, string, string) error {
				return test.usageErr
			}

			// MCP usage must flush even if the separate generation transaction or
			// inference accounting fails; no execution is retried in finalization.
			recorder := &runnerTestUsageRecorder{err: test.mcpErr}
			runner := &Runner{
				gyro:    &Gyro{db: st, mcpTools: MCPDependencies{Usage: recorder}},
				toolSet: runnerTestToolSet{usage: []mcp.ToolUsage{{ServerID: ulid.Make(), Invocations: 1}}},
				generation: &models.Generation{
					ReleaseID: ulid.NullULID{ULID: ulid.Make(), Valid: true},
				},
			}
			err = runner.Finalize(context.Background(), &task.Output{}, executionErr)
			require.Equal(t, executionErr.Error(), runner.generation.Error.String)

			require.Equal(t, 1, recorder.calls)
			if test.usageErr == nil && test.persistErr == nil && test.mcpErr == nil {
				require.NoError(t, err)
			} else {
				for _, want := range []error{test.usageErr, test.persistErr, test.mcpErr} {
					if want != nil {
						require.ErrorIs(t, err, want)
					}
				}
				require.NotErrorIs(t, err, executionErr)
			}
		})
	}
}

// Verifies execution kinds are resolved correctly from task metadata.
func TestRunnerResolveExecutionPolicyChecksMetadata(t *testing.T) {
	for _, test := range []struct {
		name      string
		initial   execution.Kind
		value     any
		want      execution.Kind
		wantError bool
	}{
		{
			name:    "experiment",
			initial: execution.Experiment,
			value:   string(execution.Experiment),
			want:    execution.Experiment,
		},
		{
			name:  "release",
			value: string(execution.Release),
			want:  execution.Release,
		},
		{
			name:  "usage only",
			value: string(execution.UsageOnly),
			want:  execution.UsageOnly,
		},
		{
			name:      "missing",
			wantError: true,
		},
		{
			name:      "wrong type",
			value:     3,
			wantError: true,
		},
		{
			name:      "unknown",
			value:     "other",
			wantError: true,
		},
		{
			name:      "conflict",
			initial:   execution.Experiment,
			value:     string(execution.Release),
			wantError: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tsk := &task.Task{Metadata: metadata.Metadata{}}
			if test.value != nil {
				tsk.Metadata[execution.MetadataKey] = test.value
			}
			runner := &Runner{kind: test.initial}
			err := runner.resolveExecutionPolicy(tsk)
			if test.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, runner.kind)
		})
	}
}

// Verifies invalid policy is rejected before provider access.
func TestRunnerPrepareRejectsMissingPolicyBeforeStorage(t *testing.T) {
	runner := &Runner{gyro: &Gyro{}}
	err := runner.Prepare(context.Background(), &task.Task{})
	require.ErrorContains(t, err, "execution kind")
}

// Incomplete experiment attribution must fail before inference can start.
func TestRunnerPrepareExperimentFailures(t *testing.T) {
	for _, test := range []struct {
		name       string
		generation *models.Generation
		modelID    ulid.ULID
		want       error
	}{
		{name: "missing generation", want: ErrExperimentRunnerGenerationRequired},
		{name: "missing model ID", generation: &models.Generation{}, want: ErrExperimentRunnerModelIDRequired},
		{name: "model lookup fails", generation: &models.Generation{}, modelID: ulid.Make(), want: errors.ErrNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///prepare-experiment-failure")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			var lookups int
			backend.OnRetrieveModel = func(id sql.NamedArg) (*models.Model, error) {
				lookups++
				require.Equal(t, test.modelID, id.Value)
				return nil, errors.ErrNotFound
			}
			runner := &Runner{gyro: &Gyro{db: st}, generation: test.generation, modelID: test.modelID}
			tsk := &task.Task{}
			require.NoError(t, execution.Stamp(tsk, execution.Experiment))

			require.ErrorIs(t, runner.Prepare(context.Background(), tsk), test.want)
			if test.modelID.IsZero() {
				require.Zero(t, lookups, "invalid attribution must not query providers")
			} else {
				require.Equal(t, 1, lookups)
			}
		})
	}
}

// Converts output usage into a persistence delta.
func TestExecutionUsageConvertsOutput(t *testing.T) {
	t.Run("nil output", func(t *testing.T) {
		require.Equal(t, models.Usage{}, executionUsage(nil, nil))
	})

	t.Run("usage and execution error", func(t *testing.T) {
		started := time.Now()
		output := &task.Output{
			Started:  started,
			Finished: started.Add(1500 * time.Millisecond),
			Usage: task.Usage{
				Invocations:  2,
				InputTokens:  3,
				OutputTokens: 4,
				TotalTokens:  7,
				APICost:      0.25,
				EnergyCost:   0.05,
			},
		}

		usage := executionUsage(output, errors.New("inference failed"))
		require.Equal(t, uint64(2), usage.Invocations)
		require.Equal(t, uint64(1), usage.Errors)
		require.Equal(t, 1500*time.Millisecond, usage.Latency.Total())
		require.Equal(t, int64(3), usage.InputTokens.Total())
		require.Equal(t, int64(4), usage.OutputTokens.Total())
		require.Equal(t, int64(7), usage.TotalTokens.Total())
		require.Equal(t, 0.25, usage.APICost.Total())
		require.Equal(t, 0.05, usage.EnergyCost.Total())
	})
}

// Records MCP usage only when a tool set reports deltas.
func TestRunnerRecordMCPUsage(t *testing.T) {
	usage := []mcp.ToolUsage{{ServerID: mcp.ServerID(ulid.Make()), Invocations: 2, Errors: 1}}

	t.Run("no tool set", func(t *testing.T) {
		runner := &Runner{}
		require.NoError(t, runner.recordMCPUsage(context.Background()))
	})

	t.Run("empty usage", func(t *testing.T) {
		runner := &Runner{toolSet: runnerTestToolSet{}}
		require.NoError(t, runner.recordMCPUsage(context.Background()))
	})

	t.Run("missing recorder", func(t *testing.T) {
		runner := &Runner{
			gyro:    &Gyro{},
			toolSet: runnerTestToolSet{usage: usage},
		}
		require.ErrorContains(t, runner.recordMCPUsage(context.Background()), "usage recorder is required")
	})

	t.Run("records usage", func(t *testing.T) {
		recorder := &runnerTestUsageRecorder{}
		runner := &Runner{
			gyro:    &Gyro{mcpTools: MCPDependencies{Usage: recorder}},
			toolSet: runnerTestToolSet{usage: usage},
		}

		require.NoError(t, runner.recordMCPUsage(context.Background()))
		require.Equal(t, 1, recorder.calls)
		require.Equal(t, usage, recorder.usage)
	})

	t.Run("returns recorder failure", func(t *testing.T) {
		recordErr := errors.New("database unavailable")
		runner := &Runner{
			gyro:    &Gyro{mcpTools: MCPDependencies{Usage: &runnerTestUsageRecorder{err: recordErr}}},
			toolSet: runnerTestToolSet{usage: usage},
		}

		require.ErrorIs(t, runner.recordMCPUsage(context.Background()), recordErr)
	})
}

// runnerTestToolSet supplies a fixed usage snapshot.
type runnerTestToolSet struct {
	usage []mcp.ToolUsage
}

// Definitions returns no tools for usage accounting tests.
func (s runnerTestToolSet) Definitions() []mcp.Tool { return nil }

// ServerID reports no server mapping for usage accounting tests.
func (s runnerTestToolSet) ServerID(mcp.ToolID) (mcp.ServerID, bool) { return ulid.Zero, false }

// ExecuteTool returns an empty result for usage accounting tests.
func (s runnerTestToolSet) ExecuteTool(context.Context, mcp.ToolID, json.RawMessage) (mcp.ToolResult, error) {
	return mcp.ToolResult{}, nil
}

// Usage returns the configured usage snapshot.
func (s runnerTestToolSet) Usage() []mcp.ToolUsage { return s.usage }

// runnerTestUsageRecorder records usage deltas for assertions.
type runnerTestUsageRecorder struct {
	usage []mcp.ToolUsage
	calls int
	err   error
}

// RecordToolUsage saves the provided test deltas or returns the configured error.
func (r *runnerTestUsageRecorder) RecordToolUsage(_ context.Context, usage []mcp.ToolUsage) error {
	r.calls++
	r.usage = usage
	return r.err
}
