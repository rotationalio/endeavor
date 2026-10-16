package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	stderrors "errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
	storemock "go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

//=======================
// OutputText
//=======================

// Ensures outputText correctly converts various input types to sql.NullString.
func TestOutputText(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		expect sql.NullString
	}{
		{
			name:   "nil",
			input:  nil,
			expect: sql.NullString{},
		},
		{
			name:  "string",
			input: "plain text",
			expect: sql.NullString{
				String: "plain text",
				Valid:  true,
			},
		},
		{
			name:  "raw JSON",
			input: json.RawMessage(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "bytes",
			input: []byte(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "structured value",
			input: map[string]string{"domain": "Healthcare"},
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := outputText(test.input)
			require.NoError(t, err)
			require.Equal(t, test.expect, actual)
		})
	}
}

// TestPersistGenerationWhenUsageFails verifies that generation persistence and
// usage recording use separate transactions.
func TestPersistGenerationWhenUsageFails(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	executionErr := stderrors.New("inference failed after partial output")
	expectedErr := stderrors.New("usage recording failed")
	var persisted *models.Generation
	persistedGenerations := make(map[ulid.ULID]*models.Generation)
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		persisted = generation
		persistedGenerations[generation.ID] = generation
		return nil, nil
	}
	backend.OnRetrieveGeneration = func(id ulid.ULID) (*models.Generation, error) {
		return persistedGenerations[id], nil
	}
	backend.OnRecordUsage = func(*models.Generation, string, string) error {
		return expectedErr
	}

	g := &Gyro{db: st}
	generation := &models.Generation{ExperimentID: ulid.NullULID{ULID: ulid.Make(), Valid: true}}
	saved, err := g.persistGeneration(context.Background(), generation, &task.Output{
		Output: "output",
		Model:  task.Model{Slug: "model"},
	}, executionErr, ulid.Make(), ulid.Make())
	require.ErrorIs(t, err, executionErr)
	require.ErrorIs(t, err, expectedErr)
	require.NotNil(t, persisted)
	require.Same(t, persisted, saved)
	require.Equal(t, executionErr.Error(), persisted.Error.String)
	require.Equal(t, "output", persisted.OutputText.String)
	require.JSONEq(t, `{"slug":"model"}`, string(persisted.Model.JSONB))
	retrieved, err := st.RetrieveGeneration(context.Background(), persisted.ID)
	require.NoError(t, err)
	require.Same(t, persisted, retrieved)
	backend.AssertCalls(t, storemock.CreateGeneration, 1)
	backend.AssertCalls(t, storemock.RecordUsage, 1)
}

// Finalize saves inference failures in the generation, but only returns errors
// from saving or recording usage. Horizon already returns the inference failure.
func TestRunnerFinalizeReturnsOnlyPersistenceErrors(t *testing.T) {
	executionErr := stderrors.New("inference failed")
	usageErr := stderrors.New("usage recording failed")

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
