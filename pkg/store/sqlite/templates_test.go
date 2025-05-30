package sqlite_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListPromptTemplates() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// List prompt templates for a specific task
		taskID := mustParseHexULID("0196fdc845ba75f266e3911ca4df4af6")
		task, err := s.store.GetTask(ctx, taskID)
		require.NoError(err, "failed to get task")
		require.NotNil(task, "task should not be nil")

		err = s.store.ListPromptTemplates(ctx, task)
		require.NoError(err, "failed to list prompt templates")

		templates, err := task.PromptTemplates()
		require.NoError(err, "failed to retrieve prompt templates from task model")
		require.Len(templates, 1, "expected 1 prompt templates for the task")

		for _, pt := range templates {
			require.NotNil(pt, "prompt template should not be nil")
			require.Equal(taskID, pt.TaskID, "prompt template should belong to the correct task")
			require.NotEmpty(pt.Messages, "prompt template messages should not be empty")
		}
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
			TaskID: task.ID,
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
