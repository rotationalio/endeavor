package web_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListTasks() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Task fixtures for the database
	tasks := []*models.Task{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JXK158X28MFTXFPABZG5ZF6K"),
			},
			Name:        "Document Search",
			Description: "Extracts relevant information from documents.",
			Type:        enum.TaskSummarization,
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JXK15E80R2GVKBEKYDRJW20K"),
			},
			Name:        "Question Answering",
			Description: "Answers questions based on provided context.",
			Type:        enum.TaskQuestionAnswering,
		},
	}
	tasks[0].SetPromptTemplates([]*models.PromptTemplate{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name: "Document Search Prompt",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Search this document for relevant information: {{.Document}}",
					Type:    enum.TemplateFormatGo,
				},
			},
		},
	})
	tasks[0].SetMetrics([]*models.Metric{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Criterion: models.Criterion{
				Name:        "Precision",
				Description: "Measures the relevance of retrieved documents.",
				Type:        enum.MetricTypeNumeric,
			},
		},
	})
	tasks[1].SetPromptTemplates([]*models.PromptTemplate{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name: "Question Answering Prompt",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Answer the question based on the context: {{.Context}}",
					Type:    enum.TemplateFormatGo,
				},
			},
		},
	})
	tasks[1].SetMetrics([]*models.Metric{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Criterion: models.Criterion{
				Name:        "Accuracy",
				Description: "Measures the correctness of answers.",
				Type:        enum.MetricTypeNumeric,
			},
		},
	})

	// Insert tasks into the database
	mock := s.getMockStore()
	for _, task := range tasks {
		mock.SetTaskFixture(task)
	}

	s.T().Run("NoTasks", func(t *testing.T) {
		rep, err := s.client.ListTasks(ctx, ulid.Make())
		require.NoError(t, err, "could not list tasks")
		require.Empty(t, rep.Tasks, "expected no tasks to be returned")
	})

	s.T().Run("Success", func(t *testing.T) {
		rep, err := s.client.ListTasks(ctx, tasks[0].WorkflowID)
		require.NoError(t, err, "could not list tasks")
		require.Len(t, rep.Tasks, 2, "expected two tasks to be returned")

		for i, task := range rep.Tasks {
			require.Equal(t, tasks[i].ID, task.ID, "task ID should match")
			require.Equal(t, tasks[i].Name, task.Name, "task name should match")
			require.Equal(t, tasks[i].Description, task.Description, "task description should match")
			require.Equal(t, tasks[i].Type.String(), task.Type, "task type should match")
		}
	})
}

func (s *serverTestSuite) TestCreateTask() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	validTask := &api.Task{
		Name:        "Document Search",
		Description: "Extracts relevant information from documents.",
		Type:        enum.TaskSummarization.String(),
		PromptTemplates: []*api.PromptTemplate{
			{
				Name: "Document Search Prompt",
				Messages: []*api.MessageTemplate{
					{
						Role:    "user",
						Content: "Search this document for relevant information: {{.Document}}",
						Type:    "go",
					},
				},
			},
		},
		Metrics: []*api.Metric{
			{
				Name:        "Precision",
				Description: "Measures the relevance of retrieved documents.",
				Type:        enum.MetricTypeNumeric.String(),
			},
		},
	}

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()
		experimentID := ulid.Make()

		// Create a mock experiment to associate the task with
		mock := s.getMockStore()
		mock.SetExperimentFixture(&models.Experiment{
			BaseModel: models.BaseModel{
				ID: experimentID,
			},
		})

		rep, err := s.client.CreateTask(ctx, experimentID, validTask)
		require.NoError(t, err, "could not create task")
		require.NotEmpty(t, rep.ID, "task ID should be set in response")
		require.Equal(t, validTask.Name, rep.Name, "task name should match")
		require.Equal(t, validTask.Description, rep.Description, "task description should match")
		require.Equal(t, validTask.Type, rep.Type, "task type should match")
		require.Len(t, rep.PromptTemplates, 1, "task should have one prompt template")
		require.Len(t, rep.Metrics, 1, "task should have one metric")
	})

	s.T().Run("MissingTemplates", func(t *testing.T) {
		task := &api.Task{
			Name:        "Document Search",
			Description: "Extracts relevant information from documents.",
			Type:        enum.TaskSummarization.String(),
			Metrics: []*api.Metric{
				{
					Name:        "Precision",
					Description: "Measures the relevance of retrieved documents.",
					Type:        enum.MetricTypeNumeric.String(),
				},
			},
		}
		experimentID := ulid.Make()

		_, err := s.client.CreateTask(ctx, experimentID, task)
		require.Error(t, err, "should return an error when prompt templates are missing")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.CreateTask(ctx, ulid.Make(), validTask)
		require.Error(t, err, "should return an error when creating task for non-existent experiment")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestGetTask() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	taskID := ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0")
	mock := s.getMockStore()

	// Create a mock task to retrieve
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: taskID,
		},
		Name:        "Document Search",
		Description: "Extracts relevant information from documents.",
		Type:        enum.TaskSummarization,
	}
	task.SetPromptTemplates([]*models.PromptTemplate{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name: "Document Search Prompt",
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Search this document for relevant information: {{.Document}}",
					Type:    enum.TemplateFormatGo,
				},
			},
		},
	})
	task.SetMetrics([]*models.Metric{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Criterion: models.Criterion{
				Name:        "Precision",
				Description: "Measures the relevance of retrieved documents.",
				Type:        enum.MetricTypeNumeric,
			},
		},
	})
	mock.SetTaskFixture(task)

	s.T().Run("Success", func(t *testing.T) {
		rep, err := s.client.GetTask(ctx, taskID)
		require.NoError(t, err, "could not get task")
		require.Equal(t, taskID, rep.ID, "task ID should match")
		require.Equal(t, "Document Search", rep.Name, "task name should match")
		require.Equal(t, "Extracts relevant information from documents.", rep.Description, "task description should match")
		require.Equal(t, enum.TaskSummarization.String(), rep.Type, "task type should match")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.GetTask(ctx, ulid.Make())
		require.Error(t, err, "should return an error when task not found")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateTask() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.Task{
		Name:        "Summarization Task",
		Description: "This is an updated task description.",
		Type:        enum.TaskSummarization.String(),
		PromptTemplates: []*api.PromptTemplate{
			{
				Name: "Summarization Prompt",
				Messages: []*api.MessageTemplate{
					{
						Role:    "user",
						Content: "Summarize the following document: {{.Document}}",
						Type:    "go",
					},
				},
			},
		},
		Metrics: []*api.Metric{
			{
				Name:        "Readability Score",
				Description: "Measures the readability of the summary.",
				Type:        enum.MetricTypeNumeric.String(),
			},
		},
	}

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		// Set up a mock task to update
		task := &models.Task{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Summarization Task",
			Description: "Summarizes documents.",
			Type:        enum.TaskSummarization,
		}
		task.SetPromptTemplates([]*models.PromptTemplate{
			{
				Name: "Summarization Prompt",
				Messages: models.MessageTemplateList{
					{
						Role:    enum.RoleTypeUser,
						Content: "Summarize the following document: {{.Document}}",
						Type:    enum.TemplateFormatGo,
					},
				},
			},
		})
		task.SetMetrics([]*models.Metric{
			{
				Criterion: models.Criterion{
					Name:        "Readability Score",
					Description: "Measures the readability of the summary.",
					Type:        enum.MetricTypeNumeric,
				},
			},
		})
		mock := s.getMockStore()
		mock.SetTaskFixture(task)

		update.ID = task.ID
		rep, err := s.client.UpdateTask(ctx, update)
		require.NoError(t, err, "could not update task")
		require.Equal(t, task.ID, rep.ID, "task ID should match")
		require.NotEqual(t, task.Description, rep.Description, "task description should be updated")
	})

	s.T().Run("InvalidTask", func(t *testing.T) {
		task := &api.Task{
			ID:          ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			Description: "Summarizes documents",
			Type:        enum.TaskSummarization.String(),
		}
		_, err := s.client.UpdateTask(ctx, task)
		require.Error(t, err, "should return an error when task name is missing")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.UpdateTask(ctx, &api.Task{
			ID:          ulid.Make(),
			Name:        "Non-existent Task",
			Description: "This task does not exist.",
			Type:        enum.TaskSummarization.String(),
			PromptTemplates: []*api.PromptTemplate{
				{
					Name: "Summarization Prompt",
					Messages: []*api.MessageTemplate{
						{
							Role:    "user",
							Content: "Summarize the following document: {{.Document}}",
							Type:    "go",
						},
					},
				},
			},
			Metrics: []*api.Metric{
				{
					Name:        "Readability Score",
					Description: "Measures the readability of the summary.",
					Type:        enum.MetricTypeNumeric.String(),
				},
			},
		})
		require.Error(t, err, "should return an error when updating non-existent task")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteTask() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	taskID := ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0")
	mock := s.getMockStore()

	// Create a mock task to delete
	mock.SetTaskFixture(&models.Task{
		BaseModel: models.BaseModel{
			ID: taskID,
		},
		Name:        "Document Search",
		Description: "Extracts relevant information from documents.",
		Type:        enum.TaskSummarization,
	})

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		err := s.client.DeleteTask(ctx, taskID)
		require.NoError(t, err, "could not delete task")

		// Verify the task was deleted
		_, err = s.getMockStore().GetTask(ctx, taskID)
		require.Error(t, err, "should return an error when getting deleted task")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		err := s.client.DeleteTask(ctx, ulid.Make())
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}
