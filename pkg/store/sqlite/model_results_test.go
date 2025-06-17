package sqlite_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListModelResults() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List all model results with a default cursor
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

		page, err := s.store.ListModelResults(ctx, runID, ulid.Null, cursor)
		require.NoError(err, "failed to list model results")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.ModelResults, 2, "expected 2 model results, have the fixtures changed?")

		// Should be no next page cursor since all results fit on one page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.Nil(page.NextPage, "expected no next page cursor")
		for _, result := range page.ModelResults {
			require.NotEmpty(result.ID, "model result ID should not be empty")
			require.NotEmpty(result.ModelID, "model result model ID should not be empty")
			require.NotEmpty(result.RunID, "model result run ID should not be empty")
			require.NotEmpty(result.PromptTemplateID, "model result prompt template ID should not be empty")
			require.NotEmpty(result.ClassID, "model result class ID should not be empty")
			require.NotEmpty(result.TestCaseID, "model result test case ID should not be empty")
			require.NotEmpty(result.AsyncTaskID, "model result async task ID should not be empty")
			require.NotEmpty(result.Status, "model result status should not be empty")
			require.NotZero(result.Created, "model result created time should not be zero")
			require.NotZero(result.Modified, "model result modified time should not be zero")
		}

		// Ensure that model parameters are correctly deserialized
		expectedParams := models.ModelParameters{
			"temperature": 0.7,
		}
		require.Equal(expectedParams, page.ModelResults[0].ModelParams, "incorrect model parameters retrieved for model result")
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List model results, one per page
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)

		page, err := s.store.ListModelResults(ctx, runID, ulid.Null, cursor)
		require.NoError(err, "failed to list model results with pagination")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.ModelResults, 1, "expected 1 model result on this page")

		// Ensure the first result is returned
		firstResult := page.ModelResults[0]
		require.NotEmpty(firstResult.ID, "model result ID should not be empty")
		require.Equal(runID, firstResult.RunID, "model result run ID should match")
		require.NotEmpty(firstResult.ModelID, "model result model ID should not be empty")

		// Pagination cursor should be set for the next page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.NotNil(page.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListModelResults(ctx, runID, ulid.Null, page.NextPage)
		require.NoError(err, "failed to list model results with next page cursor")
		require.NotNil(nextPage, "returned next page should not be nil")
		require.Len(nextPage.ModelResults, 1, "expected 1 model result on the next page")
		require.NotNil(nextPage.PrevPage, "expected a previous page cursor")
		require.Nil(nextPage.NextPage, "expected no more pages")
		require.NotEqual(firstResult.ID, nextPage.ModelResults[0].ID, "next page should have a different model result")

		// Fetch the previous page
		prevPage, err := s.store.ListModelResults(ctx, runID, ulid.Null, nextPage.PrevPage)
		require.NoError(err, "failed to list model results with previous page cursor")
		require.NotNil(prevPage, "returned previous page should not be nil")
		require.Len(prevPage.ModelResults, 1, "expected 1 model result on the previous page")
		require.Equal(firstResult.ID, prevPage.ModelResults[0].ID, "previous page should return the first model result")
		require.Nil(prevPage.PrevPage, "expected no previous page cursor for the first page")
		require.NotEmpty(prevPage.NextPage, "expected a next page cursor for the first page")
	})

	s.T().Run("FilterByClassID", func(t *testing.T) {
		// List model results filtered by class ID
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		classID := mustParseHexULID("01972313ec9e033549782f3a772765d9")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

		page, err := s.store.ListModelResults(ctx, runID, classID, cursor)
		require.NoError(err, "failed to list model results with class ID filter")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.ModelResults, 1, "expected 1 model result for the specified class ID")

		// Ensure the result matches the class ID
		result := page.ModelResults[0]
		require.Equal(classID, result.ClassID, "model result class ID should match the filter")
	})
}

func (s *storeTestSuite) TestGetModelResult() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Retrieve a model result by ID
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2c")
		result, err := s.store.GetModelResult(ctx, id)
		require.NoError(err, "failed to get model result")
		require.NotNil(result, "expected model result to be non-nil")
		require.Equal(id, result.ID, "model result ID should match")
		require.NotEmpty(result.ModelID, "model result model ID should not be empty")
		require.NotEmpty(result.RunID, "model result run ID should not be empty")
		require.NotEmpty(result.PromptTemplateID, "model result prompt template ID should not be empty")
		require.NotEmpty(result.ClassID, "model result class ID should not be empty")
		require.NotEmpty(result.TestCaseID, "model result test case ID should not be empty")
		require.NotEmpty(result.AsyncTaskID, "model result async task ID should not be empty")
		require.NotZero(result.Created, "model result created time should not be zero")
		require.NotZero(result.Modified, "model result modified time should not be zero")
		require.Equal(enum.TaskStatusCompleted, result.Status, "model result status should be completed")

		// Ensure that model parameters are correctly deserialized
		expectedParams := models.ModelParameters{
			"temperature": 0.7,
		}
		require.Equal(expectedParams, result.ModelParams, "incorrect model parameters retrieved for model result")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to get a non-existent model result
		result, err := s.store.GetModelResult(ctx, ulid.Make())
		require.Error(err, "expected error when getting non-existent model result")
		require.Nil(result, "expected model result to be nil for non-existent ID")
		require.ErrorIs(err, errors.ErrNotFound, "error should be ErrNotFound for non-existent model result")
	})
}

func (s *storeTestSuite) TestCreateModelResult() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new model result
		result := &models.ModelResult{
			RunID:            mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00"),
			ModelID:          mustParseHexULID("01972313ec9ed6314092481f2ecab12e"),
			TestCaseID:       mustParseHexULID("01971c8b6ab06c9e92a7428f3a20f7ae"),
			PromptTemplateID: mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f"),
			ClassID:          mustParseHexULID("01972313ec9e033549782f3a772765d9"),
			AsyncTaskID:      "async-task-123",
			Status:           enum.TaskStatusCreated,
			ModelParams: models.ModelParameters{
				"temperature": 0.5,
			},
		}

		err := s.store.CreateModelResult(ctx, result)
		require.NoError(err, "failed to create model result")

		// Verify the created model result
		fetchedResult, err := s.store.GetModelResult(ctx, result.ID)
		require.NoError(err, "failed to get created model result")
		require.Equal(result.ID, fetchedResult.ID, "model result ID should match")
		require.Equal(result.RunID, fetchedResult.RunID, "model result run ID should match")
		require.Equal(result.ModelID, fetchedResult.ModelID, "model result model ID should match")
		require.Equal(result.TestCaseID, fetchedResult.TestCaseID, "model result test case ID should match")
		require.Equal(result.PromptTemplateID, fetchedResult.PromptTemplateID, "model result prompt template ID should match")
		require.Equal(result.ClassID, fetchedResult.ClassID, "model result class ID should match")
		require.Equal(result.AsyncTaskID, fetchedResult.AsyncTaskID, "model result async task ID should match")
		require.Equal(result.Status, fetchedResult.Status, "model result status should match")
		require.Equal(result.ModelParams, fetchedResult.ModelParams, "model result parameters should match")
		require.NotZero(fetchedResult.Created, "model result created time should not be zero")
		require.NotZero(fetchedResult.Modified, "model result modified time should not be zero")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		result := &models.ModelResult{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateModelResult(ctx, result)
		require.ErrorIs(err, errors.ErrIDOnCreate, "expected error when creating model result with ID")
	})
}

func (s *storeTestSuite) TestUpdateModelResult() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Update an existing model result
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2c")
		result, err := s.store.GetModelResult(ctx, id)
		require.NoError(err, "failed to get model result for update")
		require.NotNil(result, "model result should not be nil")

		// Modify the status and output
		result.Status = enum.TaskStatusCompleted
		result.Output = sql.NullString{
			String: "This is the generated output from the model.",
			Valid:  true,
		}

		err = s.store.UpdateModelResult(ctx, result)
		require.NoError(err, "failed to update model result")

		// Verify the updated model result
		updatedResult, err := s.store.GetModelResult(ctx, id)
		require.NoError(err, "failed to get updated model result")
		require.Equal(enum.TaskStatusCompleted, updatedResult.Status, "model result status should be updated")
		require.Equal(result.Output, updatedResult.Output, "model result output should be updated")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to update a non-existent model result
		result := &models.ModelResult{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.UpdateModelResult(ctx, result)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestDeleteModelResult() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Delete an existing model result
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2c")
		err := s.store.DeleteModelResult(ctx, id)
		require.NoError(err, "failed to delete model result")

		// Verify the model result is deleted
		result, err := s.store.GetModelResult(ctx, id)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for deleted model result")
		require.Nil(result, "model result should be nil after deletion")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to delete a non-existent model result
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2d")
		err := s.store.DeleteModelResult(ctx, id)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for non-existent model result")
	})
}
