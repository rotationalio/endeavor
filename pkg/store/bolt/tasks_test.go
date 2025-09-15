package bolt_test

import (
	"context"
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func TestListTasks(t *testing.T) {
	t.Run("ListTasks", func(t *testing.T) {
		// Test listing tasks from the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the tasks bucket does not exist
	})

	t.Run("MultiplePages", func(t *testing.T) {
		// Test listing tasks across multiple pages
	})
}

func (s *boltTestSuite) TestCreateTask() {
	agent := &models.Agent{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "Athena",
		Description: "Information Retrieval",
	}
	err := s.store.CreateAgent(context.Background(), agent)
	s.NoError(err, "should create agent without error")
	defer s.resetStore()

	s.Run("CreateTask", func() {
		// Test creating a new task in the store
		task := &models.Task{
			AgentID:     agent.ID,
			Name:        "Document Search",
			Description: "Extracts relevant information from documents.",
		}

		task.SetMetrics([]*models.Metric{
			{
				Criterion: models.Criterion{
					Name:        "Precision",
					Description: "Measures the relevance of retrieved documents.",
					Type:        enum.MetricTypeNumeric,
				},
			},
		})

		task.SetTestCases([]*models.TestCase{
			{
				InputContext: &models.InputContext{
					Value: map[string]any{
						"document": "Sample document content",
					},
					Mime: enum.MimeTypeApplicationJSON,
				},
			},
		})

		err := s.store.CreateTask(context.Background(), task)
		s.NoError(err, "should create task without error")
		s.NotEmpty(task.ID, "task ID should be set")
	})

	s.Run("BucketNotFound", func() {
		// Test that an error is returned if the tasks bucket does not exist
	})
}

func (s *boltTestSuite) TestGetTask() {
	// Create an agent to associate the task with
	agent := &models.Agent{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "Athena",
		Description: "Information Retrieval",
	}
	err := s.store.CreateAgent(context.Background(), agent)
	s.NoError(err, "should create agent without error")

	// Create a task to retrieve
	task := &models.Task{
		AgentID:     agent.ID,
		Name:        "Document Search",
		Description: "Extracts relevant information from documents.",
	}

	task.SetMetrics([]*models.Metric{
		{
			Criterion: models.Criterion{
				Name:        "Precision",
				Description: "Measures the relevance of retrieved documents.",
				Type:        enum.MetricTypeNumeric,
			},
		},
	})

	task.SetTestCases([]*models.TestCase{
		{
			InputContext: &models.InputContext{
				Value: map[string]any{
					"document": "Sample document content",
				},
				Mime: enum.MimeTypeApplicationJSON,
			},
		},
	})
	err = s.store.CreateTask(context.Background(), task)
	s.NoError(err, "should create task without error")
	defer s.resetStore()

	s.Run("GetTask", func() {
		// Test retrieving a task by ID
		rep, err := s.store.GetTask(context.Background(), task.ID)
		s.NoError(err, "should get task without error")
		s.Equal(task.ID, rep.ID, "task ID should match")
	})

	s.Run("NotFound", func() {
		// Test that an error is returned if the task does not exist
	})
}

func TestUpdateTask(t *testing.T) {
	t.Run("UpdateTask", func(t *testing.T) {
		// Test updating an existing task
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the task does not exist
	})
}

func TestDeleteTask(t *testing.T) {
	t.Run("DeleteTask", func(t *testing.T) {
		// Test deleting a task by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the task does not exist
	})
}
