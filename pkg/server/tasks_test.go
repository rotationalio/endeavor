package server_test

import (
	"context"
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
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
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JXK15E80R2GVKBEKYDRJW20K"),
			},
			Name:        "Question Answering",
			Description: "Answers questions based on provided context.",
		},
	}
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

	s.Run("NoTasks", func() {
		rep, err := s.client.ListTasks(ctx, ulid.Make())
		s.NoError(err, "could not list tasks")
		s.Empty(rep.Tasks, "expected no tasks to be returned")
	})

	s.Run("Success", func() {
		rep, err := s.client.ListTasks(ctx, tasks[0].AgentID)
		s.NoError(err, "could not list tasks")
		s.Len(rep.Tasks, 2, "expected two tasks to be returned")

		for i, task := range rep.Tasks {
			s.Equal(tasks[i].ID, task.ID, "task ID should match")
			s.Equal(tasks[i].Name, task.Name, "task name should match")
			s.Equal(tasks[i].Description, task.Description, "task description should match")
		}
	})
}

func (s *serverTestSuite) TestCreateTask() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	validTask := &api.Task{
		Name:        "Document Search",
		Description: "Extracts relevant information from documents.",
		Metrics: []*api.Metric{
			{
				Name:        "Precision",
				Description: "Measures the relevance of retrieved documents.",
				Type:        enum.MetricTypeNumeric,
			},
		},
		InputType:  enum.MimeTypeTextPlain,
		OutputType: enum.MimeTypeTextPlain,
	}

	s.Run("Success", func() {
		agentID := ulid.Make()

		// Create a mock agent to associate the task with
		mock := s.getMockStore()
		mock.SetAgentFixture(&models.Agent{
			BaseModel: models.BaseModel{
				ID: agentID,
			},
		})
		defer mock.Reset()

		rep, err := s.client.CreateTask(ctx, agentID, validTask)
		s.NoError(err, "could not create task")
		s.NotEmpty(rep.ID, "task ID should be set in response")
		s.Equal(validTask.Name, rep.Name, "task name should match")
		s.Equal(validTask.Description, rep.Description, "task description should match")
	})

	s.Run("MissingMetric", func() {
		task := &api.Task{
			Name:        "Document Search",
			Description: "Extracts relevant information from documents.",
		}
		experimentID := ulid.Make()

		_, err := s.client.CreateTask(ctx, experimentID, task)
		s.Error(err, "should return an error when metrics are missing")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("NotFound", func() {
		s.T().Skip("This test needs a more comprehensive mock")
		_, err := s.client.CreateTask(ctx, ulid.Make(), validTask)
		s.Error(err, "should return an error when creating task for non-existent agent")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestGetTask() {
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
	}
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

	s.Run("Success", func() {
		rep, err := s.client.GetTask(ctx, taskID)
		s.NoError(err, "could not get task")
		s.Equal(taskID, rep.ID, "task ID should match")
		s.Equal("Document Search", rep.Name, "task name should match")
		s.Equal("Extracts relevant information from documents.", rep.Description, "task description should match")
	})

	s.Run("NotFound", func() {
		_, err := s.client.GetTask(ctx, ulid.Make())
		s.Error(err, "should return an error when task not found")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateTask() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.Task{
		Name:        "Summarization Task",
		Description: "This is an updated task description.",
		Metrics: []*api.Metric{
			{
				Name:        "Readability Score",
				Description: "Measures the readability of the summary.",
				Type:        enum.MetricTypeNumeric,
			},
		},
	}

	s.Run("Success", func() {
		defer s.resetStore()

		// Set up a mock task to update
		task := &models.Task{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Summarization Task",
			Description: "Summarizes documents.",
		}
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
		s.NoError(err, "could not update task")
		s.Equal(task.ID, rep.ID, "task ID should match")
		s.NotEqual(task.Description, rep.Description, "task description should be updated")
	})

	s.Run("InvalidTask", func() {
		task := &api.Task{
			ID:          ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			Description: "Summarizes documents",
		}
		_, err := s.client.UpdateTask(ctx, task)
		s.Error(err, "should return an error when task name is missing")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("NotFound", func() {
		_, err := s.client.UpdateTask(ctx, &api.Task{
			ID:          ulid.Make(),
			Name:        "Non-existent Task",
			Description: "This task does not exist.",
			Metrics: []*api.Metric{
				{
					Name:        "Readability Score",
					Description: "Measures the readability of the summary.",
					Type:        enum.MetricTypeNumeric,
				},
			},
		})
		s.Error(err, "should return an error when updating non-existent task")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteTask() {
	s.T().Skip("Skipping test due to models refactor")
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
	})

	s.Run("Success", func() {
		defer s.resetStore()

		err := s.client.DeleteTask(ctx, taskID)
		s.NoError(err, "could not delete task")

		// Verify the task was deleted
		_, err = s.getMockStore().GetTask(ctx, taskID)
		s.Error(err, "should return an error when getting deleted task")
	})

	s.Run("NotFound", func() {
		err := s.client.DeleteTask(ctx, ulid.Make())
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}
