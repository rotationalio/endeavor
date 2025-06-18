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
			require.NotEmpty(experiment.Name, "experiment name should not be empty")
			require.NotEmpty(experiment.Description, "experiment description should not be empty")
			require.NotZero(experiment.Created, "experiment created time should not be zero")
			require.NotZero(experiment.Modified, "experiment modified time should not be zero")

			// Each experiment should have at least one task
			require.NotZero(experiment.NumTasks(), "experiment should have tasks")
		}
	})
}

func (s *storeTestSuite) TestGetExperiment() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("GetExperiment", func(t *testing.T) {
		// Retrieve an experiment by ID
		id := mustParseHexULID("0196fdc845ba2da5f6e3df8f6af18dae")
		experiment, err := s.store.GetExperiment(ctx, id)
		require.NoError(err, "failed to get experiment")
		require.NotNil(experiment, "expected experiment to be non-nil")
		require.Equal(id, experiment.ID, "experiment ID should match")
		require.Equal("Prompt Engineering", experiment.Name, "experiment name should match")

		// Tasks should be returned
		tasks, err := experiment.Tasks()
		require.NoError(err, "failed to get tasks for experiment")
		require.Len(tasks, 1, "expected 1 task for experiment")
		require.Equal("Summarization task", tasks[0].Name, "task name should match")
		require.Equal(1, tasks[0].NumPromptTemplates(), "task should have 1 prompt template")
		require.Equal(2, tasks[0].NumMetrics(), "task should have 2 metrics")
		require.Equal(enum.TaskSummarization, tasks[0].Type, "task type should match")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error for a non-existent experiment
		_, err := s.store.GetExperiment(ctx, ulid.ULID{})
		require.Error(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestCreateExperiment() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("CreateExperiment", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new experiment
		experiment := &models.Experiment{
			Name:        "New Experiment",
			Description: "This is a new experiment",
		}
		tasks := []*models.Task{
			{
				Name:        "Summarizer",
				Description: "Summarizes the text",
				Type:        enum.TaskSummarization,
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
		experiment.SetTasks(tasks)
		err := s.store.CreateExperiment(ctx, experiment)
		require.NoError(err, "failed to create experiment")
		require.NotEmpty(experiment.ID, "experiment ID should not be empty")
		require.NotZero(experiment.Created, "experiment created time should not be zero")
		require.NotZero(experiment.Modified, "experiment modified time should not be zero")

		// Retrieve the experiment by ID
		retrieved, err := s.store.GetExperiment(ctx, experiment.ID)
		require.NoError(err, "failed to get experiment")
		require.Equal(experiment.ID, retrieved.ID, "experiment ID should match")
		require.Equal(experiment.Name, retrieved.Name, "experiment name should match")
		require.Equal(experiment.Description, retrieved.Description, "experiment description should match")

		// Task should be created
		tasks, err = retrieved.Tasks()
		require.NoError(err, "failed to get tasks for created experiment")
		require.Len(tasks, 1, "expected 1 task for created experiment")
		task, err := s.store.GetTask(ctx, tasks[0].ID)
		require.NoError(err, "failed to get task")
		require.Equal(tasks[0].ID, task.ID, "task ID should match")

		// Prompt template should be created
		promptTemplates, err := task.PromptTemplates()
		require.NoError(err, "failed to get prompt templates for task")
		require.Len(promptTemplates, 1, "expected 1 prompt template for task")
		promptTemplate, err := s.store.GetPromptTemplate(ctx, promptTemplates[0].ID)
		require.NoError(err, "failed to get prompt template")
		require.Equal(promptTemplates[0].ID, promptTemplate.ID, "prompt template ID should match")
		require.Equal(prompt.Messages, promptTemplate.Messages, "prompt template messages should match")

		// Metrics should be created
		metrics, err := task.Metrics()
		require.NoError(err, "failed to get metrics for task")
		require.Len(metrics, 1, "expected 1 metric for task")
		metric, err := s.store.GetMetric(ctx, metrics[0].ID)
		require.NoError(err, "failed to get metric")
		require.Equal(metrics[0].ID, metric.ID, "metric ID should match")

		// Test cases should be created
		testCases, err := task.TestCases()
		require.NoError(err, "failed to get test cases for task")
		require.Len(testCases, 1, "expected 1 test case for task")
		testCase, err := s.store.GetTestCase(ctx, testCases[0].ID)
		require.NoError(err, "failed to get test case")
		require.Equal(testCases[0].ID, testCase.ID, "test case ID should match")
		require.Equal(testCases[0].Inputs, testCase.Inputs, "test case inputs should match")
		require.Equal(testCases[0].Output, testCase.Output, "test case output should match")
		require.Equal(testCases[0].OutputType, testCase.OutputType, "test case output type should match")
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
	require := s.Require()
	ctx := context.Background()

	s.T().Run("UpdateExperiment", func(t *testing.T) {
		// Update an existing experiment
		id := mustParseHexULID("0196fdc845ba2da5f6e3df8f6af18dae")
		experiment, err := s.store.GetExperiment(ctx, id)
		require.NoError(err, "failed to get experiment")
		require.NotNil(experiment, "experiment should not be nil")

		experiment.Name = "Updated Experiment"
		experiment.Description = "This is an updated experiment"
		err = s.store.UpdateExperiment(ctx, experiment)
		require.NoError(err, "failed to update experiment")

		// Retrieve the updated experiment by ID
		retrieved, err := s.store.GetExperiment(ctx, id)
		require.NoError(err, "failed to get updated experiment")
		require.Equal(experiment.ID, retrieved.ID, "experiment ID should match")
		require.Equal(experiment.Name, retrieved.Name, "experiment name should match")
		require.Equal(experiment.Description, retrieved.Description, "experiment description should match")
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
