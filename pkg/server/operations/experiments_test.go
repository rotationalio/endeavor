package operations_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks an explicit model ID and a unique model name both persist as IDs.
func TestCreateExperiment(t *testing.T) {
	for _, test := range []struct {
		name      string
		modelID   ulid.ULID
		modelName string
	}{
		{name: "model ID", modelID: ulid.Make()},
		{name: "model name", modelName: "Example model"},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Arrange the task and model records expected by this request.
			st, backend, err := store.OpenMock("mock:///")
			require.NoError(t, err)
			defer st.Close()

			taskID := ulid.Make()
			wantModelID := test.modelID
			if wantModelID.IsZero() {
				wantModelID = ulid.Make()
			}
			backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return taskID, nil }
			backend.OnListModels = func(filter.ListFilter) (tidal.Cursor[*models.Model], error) {
				return mock.SliceCursor([]*models.Model{{
					BaseModel: tidal.BaseModel{ID: wantModelID},
					Name:      "Example model",
				}}), nil
			}
			backend.OnCreateExperiment = func(experiment *models.Experiment) (sql.Result, error) {
				require.Equal(t, taskID, experiment.TaskID)
				require.Equal(t, "Example experiment", experiment.Name)
				require.Equal(t, "application/json", experiment.ContextType.String)
				require.Equal(t, modality.Text, experiment.InputModality)
				require.Equal(t, modality.Text, experiment.OutputModality)
				require.Equal(t, wantModelID, experiment.ModelID.ULID)
				require.True(t, experiment.ModelID.Valid)
				return nil, nil
			}

			// Create the experiment using the selected model reference.
			out, err := operations.CreateExperiment(context.Background(), st, taskID.String(), ulid.ULID{}, &api.Experiment{
				Name:           "Example experiment",
				ContextType:    "application/json",
				InputModality:  modality.Text,
				OutputModality: modality.Text,
				ModelID:        test.modelID,
				ModelName:      test.modelName,
			})

			require.NoError(t, err)
			require.Equal(t, "Example experiment", out.Name)
			require.Equal(t, "application/json", out.ContextType)
			require.Equal(t, modality.Text, out.InputModality)
			require.Equal(t, modality.Text, out.OutputModality)
			require.Equal(t, test.modelName, out.ModelName)
			require.Equal(t, wantModelID, out.ModelID)
		})
	}
}
