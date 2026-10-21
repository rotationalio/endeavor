package gyro

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// Finalize saves inference failures in the generation, but only returns errors
// from saving or recording usage. Horizon already returns the inference failure.
func TestRunnerFinalizeReturnsOnlyPersistenceErrors(t *testing.T) {
	executionErr := errors.New("inference failed")
	usageErr := errors.New("usage recording failed")

	for _, test := range []struct {
		name     string
		usageErr error
	}{
		{name: "execution failure only"},
		{name: "execution and accounting failures", usageErr: usageErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			backend.OnCreateGeneration = func(*models.Generation) (sql.Result, error) {
				return nil, nil
			}
			backend.OnRecordUsage = func(*models.Generation, string, string) error {
				return test.usageErr
			}

			runner := &Runner{
				gyro: &Gyro{db: st},
				generation: &models.Generation{
					ReleaseID: ulid.NullULID{ULID: ulid.Make(), Valid: true},
				},
			}
			err = runner.Finalize(context.Background(), &task.Output{}, executionErr)
			require.Equal(t, executionErr.Error(), runner.generation.Error.String)

			if test.usageErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, test.usageErr)
				require.NotErrorIs(t, err, executionErr)
			}
		})
	}
}
