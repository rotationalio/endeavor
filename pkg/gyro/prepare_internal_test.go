package gyro

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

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
