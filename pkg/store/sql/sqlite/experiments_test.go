package sqlite_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListExperiments() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("ListExperiments", func(t *testing.T) {
		// List all experiments
		experiments, err := s.store.ListExperiments(ctx)
		require.NoError(err, "failed to list experiments")
		require.Len(experiments, 3, "expected 3 experiments, have the fixtures changed?")

		// Ensure fields are populated on the experiments
		for _, experiment := range experiments {
			require.NotEmpty(experiment.ID, "experiment ID should not be empty")
			require.NotZero(experiment.Created, "experiment created time should not be zero")
			require.NotZero(experiment.Modified, "experiment modified time should not be zero")
		}
	})
}

func (s *storeTestSuite) TestGetExperiment() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("GetExperiment", func(t *testing.T) {
		// Retrieve an experiment by ID
		id := mustParseHexULID("0196fdc845ba2da5f6e3df8f6af18dae")
		experiment, err := s.store.GetExperiment(ctx, id)
		require.NoError(err, "failed to get experiment")
		require.NotNil(experiment, "expected experiment to be non-nil")
		require.Equal(id, experiment.ID, "experiment ID should match")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error for a non-existent experiment
		_, err := s.store.GetExperiment(ctx, ulid.ULID{})
		require.Error(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestCreateExperiment() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("CreateExperiment", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new experiment
		experiment := &models.Experiment{}
		tasks := []*models.Task{
			{
				Name:        "Summarizer",
				Description: "Summarizes the text",
			},
		}
		prompt := &models.PromptTemplate{
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Summarize the following text: {{.Text}}",
					Type:    enum.TemplateFormatJinja,
				},
			},
		}
		tasks[0].SetPromptTemplates([]*models.PromptTemplate{prompt})
		tasks[0].SetMetrics([]*models.Metric{
			{
				Criterion: models.Criterion{
					Name:        "Is Accurate",
					Description: "Whether the summary is accurate",
					Type:        enum.MetricTypeBoolean,
				},
			},
		})
		tasks[0].SetTestCases([]*models.TestCase{
			{
				Inputs: map[string]*models.TypedValue{
					"Text": {
						Type:  enum.DataTypeString,
						Value: "This is a test text to summarize.",
					},
				},
				Output:     "This is a test text to summarize.",
				OutputType: enum.OutputTypeText,
			},
		})
		err := s.store.CreateExperiment(ctx, experiment)
		require.NoError(err, "failed to create experiment")
		require.NotEmpty(experiment.ID, "experiment ID should not be empty")
		require.NotZero(experiment.Created, "experiment created time should not be zero")
		require.NotZero(experiment.Modified, "experiment modified time should not be zero")

		// Retrieve the experiment by ID
		retrieved, err := s.store.GetExperiment(ctx, experiment.ID)
		require.NoError(err, "failed to get experiment")
		require.Equal(experiment.ID, retrieved.ID, "experiment ID should match")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		experiment := &models.Experiment{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateExperiment(ctx, experiment)
		require.Error(err, errors.ErrIDOnCreate, "expected ID on create error")
	})
}

func (s *storeTestSuite) TestUpdateExperiment() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("UpdateExperiment", func(t *testing.T) {
		// Update an existing experiment
		id := mustParseHexULID("0196fdc845ba2da5f6e3df8f6af18dae")
		experiment, err := s.store.GetExperiment(ctx, id)
		require.NoError(err, "failed to get experiment")
		require.NotNil(experiment, "experiment should not be nil")

		err = s.store.UpdateExperiment(ctx, experiment)
		require.NoError(err, "failed to update experiment")

		// Retrieve the updated experiment by ID
		retrieved, err := s.store.GetExperiment(ctx, id)
		require.NoError(err, "failed to get updated experiment")
		require.Equal(experiment.ID, retrieved.ID, "experiment ID should match")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error for a non-existent experiment
		experiment := &models.Experiment{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}
		err := s.store.UpdateExperiment(ctx, experiment)
		require.Error(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestDeleteExperiment() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DeleteExperiment", func(t *testing.T) {
		defer s.ResetDB()

		// Delete an existing experiment
		id := mustParseHexULID("0196fdc845ba2da5f6e3df8f6af18dae")
		err := s.store.DeleteExperiment(ctx, id)
		require.NoError(err, "failed to delete experiment")

		// Attempt to retrieve the deleted experiment by ID
		_, err = s.store.GetExperiment(ctx, id)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error for a non-existent experiment
		err := s.store.DeleteExperiment(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})
}
