package sqlite_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListPromptTemplates() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("NoCursor", func(t *testing.T) {
		// List all prompt templates if no cursor is provided
		taskID := mustParseHexULID("0196fdc845ba5b3526d2b7eb02f20574")
		out, err := s.store.ListPromptTemplates(ctx, taskID, nil)
		require.NoError(err, "failed to list prompt templates")
		require.NotNil(out, "returned page should not be nil")
		require.Len(out.PromptTemplates, 2, "expected 2 prompt templates for the task")
		require.Nil(out.PrevPage, "should not be a next page cursor when no cursor is provided")

		for _, pt := range out.PromptTemplates {
			require.NotNil(pt, "prompt template should not be nil")
			require.Equal(taskID, pt.ExperimentID, "prompt template should belong to the correct task")
			require.NotEmpty(pt.Name, "prompt template name should not be empty")
			require.NotEmpty(pt.Messages, "prompt template messages should not be empty")
		}
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List prompt templates with default cursor
		taskID := mustParseHexULID("0196fdc845ba5b3526d2b7eb02f20574")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)
		out, err := s.store.ListPromptTemplates(ctx, taskID, cursor)
		require.NoError(err, "failed to list prompt templates with default cursor")
		require.NotNil(out, "returned page should not be nil")
		require.Len(out.PromptTemplates, 2, "expected 2 prompt template for the task")

		// Pagination cursor should not be set since all results are returned
		require.Nil(out.PrevPage, "should not be a next page cursor when no previous page exists")
		require.Nil(out.NextPage, "should not be a next page cursor when all results are returned")
		for _, pt := range out.PromptTemplates {
			require.NotNil(pt, "prompt template should not be nil")
			require.Equal(taskID, pt.ExperimentID, "prompt template should belong to the correct task")
			require.NotEmpty(pt.Messages, "prompt template messages should not be empty")
		}
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List prompt templates with pagination, one per page
		taskID := mustParseHexULID("0196fdc845ba5b3526d2b7eb02f20574")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)
		out, err := s.store.ListPromptTemplates(ctx, taskID, cursor)
		require.NoError(err, "failed to list prompt templates with pagination")
		require.NotNil(out, "returned page should not be nil")
		require.Len(out.PromptTemplates, 1, "expected 1 prompt template per page")

		// Check the first prompt template
		pt := out.PromptTemplates[0]
		require.NotNil(pt, "prompt template should not be nil")
		require.Equal(taskID, pt.ExperimentID, "prompt template should belong to the correct task")
		require.NotEmpty(pt.Messages, "prompt template messages should not be empty")

		// Pagination cursor should be set for the next page
		require.Nil(out.PrevPage, "expected no previous page cursor")
		require.NotNil(out.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListPromptTemplates(ctx, taskID, out.NextPage)
		require.NoError(err, "failed to list prompt templates for next page")
		require.NotNil(nextPage, "returned next page should not be nil")
		require.Len(nextPage.PromptTemplates, 1, "expected 1 prompt template on next page")
		require.NotEqual(pt.ID, nextPage.PromptTemplates[0].ID, "next page should have a different prompt template")

		// Fetch the previous page
		prevPage, err := s.store.ListPromptTemplates(ctx, taskID, nextPage.PrevPage)
		require.NoError(err, "failed to list prompt templates for previous page")
		require.NotNil(prevPage, "returned previous page should not be nil")
		require.Len(prevPage.PromptTemplates, 1, "expected 1 prompt template on previous page")
		require.Equal(pt.ID, prevPage.PromptTemplates[0].ID, "previous page should have the same prompt template as the first page")
		require.Nil(prevPage.PrevPage, "previous page should not have a previous cursor since it's the first page")
		require.NotNil(prevPage.NextPage, "should be a next page cursor for the first page")
	})
}

func (s *storeTestSuite) TestGetPromptTemplate() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Retrieve an existing prompt template by ID
		id := mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f")
		promptTemplate, err := s.store.GetPromptTemplate(ctx, id)
		require.NoError(err, "failed to get prompt template")
		require.NotNil(promptTemplate, "prompt template should not be nil")
		require.Equal(id, promptTemplate.ID, "prompt template ID should match")
		require.Len(promptTemplate.Messages, 2, "prompt template should have 2 messages")
		require.Equal(enum.RoleTypeSystem, promptTemplate.Messages[0].Role, "first message should be system role")
		require.Equal("You are a helpful assistant", promptTemplate.Messages[0].Content, "first message content should match")
		require.Equal(enum.TemplateFormatFString, promptTemplate.Messages[0].Type, "first message format should be FString")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to retrieve a non-existent prompt template
		promptTemplate, err := s.store.GetPromptTemplate(ctx, ulid.Make())
		require.Error(err, "expected error when getting non-existent prompt template")
		require.Nil(promptTemplate, "prompt template should be nil for non-existent ID")
		require.Equal(errors.ErrNotFound, err, "error should be ErrNotFound")
	})
}

func (s *storeTestSuite) TestCreatePromptTemplate() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new prompt template
		taskID := mustParseHexULID("0196fdc845ba75f266e3911ca4df4af6")
		task, err := s.store.GetTask(ctx, taskID)
		require.NoError(err, "failed to get task")
		require.NotNil(task, "task should not be nil")

		promptTemplate := &models.PromptTemplate{
			ExperimentID: task.ID,
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "What is the weather like today?",
					Type:    enum.TemplateFormatFString,
				},
			},
		}

		err = s.store.CreatePromptTemplate(ctx, promptTemplate)
		require.NoError(err, "failed to create prompt template")

		require.NotEmpty(promptTemplate.ID, "prompt template ID should be set")
		require.NotZero(promptTemplate.Created, "prompt template created time should be set")
		require.NotZero(promptTemplate.Modified, "prompt template modified time should be set")

		// Verify the prompt template was created
		retrieved, err := s.store.GetPromptTemplate(ctx, promptTemplate.ID)
		require.NoError(err, "failed to retrieve created prompt template")
		require.Equal(promptTemplate.ID, retrieved.ID, "retrieved prompt template ID should match")
		require.Equal(promptTemplate.Messages, retrieved.Messages, "retrieved prompt template messages should match")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		promptTemplate := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreatePromptTemplate(ctx, promptTemplate)
		require.ErrorIs(err, errors.ErrIDOnCreate, "expected error when creating prompt template with ID")
	})
}

func (s *storeTestSuite) TestUpdatePromptTemplate() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Update an existing prompt template
		id := mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f")
		promptTemplate, err := s.store.GetPromptTemplate(ctx, id)
		require.NoError(err, "failed to get prompt template")
		require.NotNil(promptTemplate, "prompt template should not be nil")

		// Modify the messages
		promptTemplate.Messages[0].Content = "You are a VERY helpful assistant"

		err = s.store.UpdatePromptTemplate(ctx, promptTemplate)
		require.NoError(err, "failed to update prompt template")

		// Verify the update
		retrieved, err := s.store.GetPromptTemplate(ctx, id)
		require.NoError(err, "failed to retrieve updated prompt template")
		require.Equal(promptTemplate.ID, retrieved.ID, "updated prompt template ID should match")
		require.Equal(promptTemplate.Messages[0].Content, retrieved.Messages[0].Content, "updated message content should match")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to update a non-existent prompt template
		promptTemplate := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.UpdatePromptTemplate(ctx, promptTemplate)
		require.ErrorIs(err, errors.ErrNotFound, "expected error when updating non-existent prompt template")
	})
}

func (s *storeTestSuite) TestDeletePromptTemplate() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Delete an existing prompt template
		id := mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f")
		err := s.store.DeletePromptTemplate(ctx, id)
		require.NoError(err, "failed to delete prompt template")

		// Verify it was deleted
		promptTemplate, err := s.store.GetPromptTemplate(ctx, id)
		require.ErrorIs(err, errors.ErrNotFound, "expected error when retrieving deleted prompt template")
		require.Nil(promptTemplate, "prompt template should be nil after deletion")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to delete a non-existent prompt template
		err := s.store.DeletePromptTemplate(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "expected error when deleting non-existent prompt template")
	})
}

func (s *storeTestSuite) TestListTaskTemplates() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("NoCursor", func(t *testing.T) {
		// List task templates without a cursor
		out, err := s.store.ListTaskTemplates(ctx, nil)
		require.NoError(err, "failed to list task templates")
		require.NotNil(out, "returned page should not be nil")
		require.Len(out.TaskTemplates, 3, "expected 3 task templates, have the fixtures changed?")
		require.Nil(out.PrevPage, "should not be a next page cursor when no cursor is provided")

		for _, tt := range out.TaskTemplates {
			require.NotNil(tt, "task template should not be nil")
			require.NotEmpty(tt.Name, "task template name should not be empty")
			require.NotEmpty(tt.Description, "task template description should not be empty")
			require.NotEmpty(tt.Type, "task template type should not be empty")
			require.NotEmpty(tt.Messages, "task template messages should not be empty")
			require.NotEmpty(tt.ModelParameters, "task template model parameters should not be empty")
			require.NotEmpty(tt.Metrics, "task template metrics should not be empty")
			require.NotEmpty(tt.Created, "task template created time should not be empty")
			require.NotEmpty(tt.Modified, "task template modified time should not be empty")

			// Ensure that the prompt messages are properly deserialized
			for _, msg := range tt.Messages {
				require.NotEmpty(msg.Role, "task template message role should not be empty")
				require.NotEmpty(msg.Content, "task template message content should not be empty")
				require.NotEmpty(msg.Type, "task template message type should not be empty")
			}

			// Ensure that metrics are properly deserialized
			for _, metric := range tt.Metrics {
				require.NotEmpty(metric.Name, "task template metric name should not be empty")
				require.NotEmpty(metric.Description, "task template metric description should not be empty")
				require.NotEmpty(metric.Type, "task template metric type should not be empty")
			}
		}
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List prompt templates with a default cursor
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)
		out, err := s.store.ListTaskTemplates(ctx, cursor)
		require.NoError(err, "failed to list task templates with default cursor")
		require.NotNil(out, "returned page should not be nil")
		require.Len(out.TaskTemplates, 3, "expected 3 task templates, have the fixtures changed?")
		require.Nil(out.PrevPage, "should not be a next page cursor when no previous page exists")
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List task templates with pagination, two per page
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 2)
		out, err := s.store.ListTaskTemplates(ctx, cursor)
		require.NoError(err, "failed to list task templates with pagination")
		require.NotNil(out, "returned page should not be nil")
		require.Len(out.TaskTemplates, 2, "expected 2 task templates on the first page")

		// Check the first task template
		tt := out.TaskTemplates[0]
		require.NotNil(tt, "task template should not be nil")
		require.NotEmpty(tt.Name, "task template name should not be empty")
		require.NotEmpty(tt.Description, "task template description should not be empty")
		require.NotEmpty(tt.Type, "task template type should not be empty")

		// Pagination cursor should be set for the next page
		require.Nil(out.PrevPage, "expected no previous page cursor")
		require.NotNil(out.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListTaskTemplates(ctx, out.NextPage)
		require.NoError(err, "failed to list task templates for next page")
		require.NotNil(nextPage, "returned next page should not be nil")
		require.Len(nextPage.TaskTemplates, 1, "expected 1 task template on next page")
		require.NotEqual(tt.ID, nextPage.TaskTemplates[0].ID, "next page should have a different task template")

		// Fetch the previous page
		prevPage, err := s.store.ListTaskTemplates(ctx, nextPage.PrevPage)
		require.NoError(err, "failed to list task templates for previous page")
		require.NotNil(prevPage, "returned previous page should not be nil")
		require.Len(prevPage.TaskTemplates, 2, "expected 2 task templates on previous page")
		require.Equal(tt.ID, prevPage.TaskTemplates[1].ID, "wrong task template on previous page")
		require.Nil(prevPage.PrevPage, "previous page should not have a previous cursor since it's the first page")
		require.NotNil(prevPage.NextPage, "should be a next page cursor for the first page")
	})
}

func (s *storeTestSuite) TestGetTaskTemplate() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Retrieve an existing task template by ID
		id := mustParseHexULID("0197653e8a471fc725aabc791e78b9c7")
		taskTemplate, err := s.store.GetTaskTemplate(ctx, id)
		require.NoError(err, "failed to get task template")
		require.NotNil(taskTemplate, "task template should not be nil")
		require.Equal(id, taskTemplate.ID, "task template ID should match")
		require.NotEmpty(taskTemplate.Name, "task template name should not be empty")
		require.NotEmpty(taskTemplate.Description, "task template description should not be empty")
		require.NotEmpty(taskTemplate.Type, "task template type should not be empty")
		require.Len(taskTemplate.Messages, 2, "task template should have 2 messages")
		require.Len(taskTemplate.Metrics, 2, "task template should have 2 metrics")
		require.Len(taskTemplate.ModelParameters, 1, "task template should have 1 model parameter")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to retrieve a non-existent task template
		taskTemplate, err := s.store.GetTaskTemplate(ctx, ulid.Make())
		require.Error(err, "expected error when getting non-existent task template")
		require.Nil(taskTemplate, "task template should be nil for non-existent ID")
	})
}

func (s *storeTestSuite) TestCreateTaskTemplate() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new task template
		taskTemplate := &models.TaskTemplate{
			Name:        "Weather Query",
			Description: "A template for AI weather queries",
			Type:        enum.TaskQuestionAnswering,
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "What is the weather like today?",
					Type:    enum.TemplateFormatFString,
				},
			},
			Metrics: models.Criteria{
				{
					Name:        "response_time",
					Description: "The time taken to respond",
					Type:        enum.MetricTypeNumeric,
				},
				{
					Name:        "accuracy",
					Description: "Is the response accurate?",
					Type:        enum.MetricTypeBoolean,
				},
			},
			ModelParameters: models.ModelParameters{
				"temperature": 0.7,
			},
		}

		err := s.store.CreateTaskTemplate(ctx, taskTemplate)
		require.NoError(err, "failed to create task template")

		require.NotEmpty(taskTemplate.ID, "task template ID should be set")
		require.NotZero(taskTemplate.Created, "task template created time should be set")
		require.NotZero(taskTemplate.Modified, "task template modified time should be set")

		// Verify the task template was created
		retrieved, err := s.store.GetTaskTemplate(ctx, taskTemplate.ID)
		require.NoError(err, "failed to retrieve created task template")
		require.Equal(taskTemplate.ID, retrieved.ID, "retrieved task template ID should match")
		require.Equal(taskTemplate.Name, retrieved.Name, "retrieved task template name should match")
		require.Equal(taskTemplate.Messages, retrieved.Messages, "retrieved task template messages should match")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		taskTemplate := &models.TaskTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateTaskTemplate(ctx, taskTemplate)
		require.ErrorIs(err, errors.ErrIDOnCreate, "expected error when creating task template with ID")
	})
}
