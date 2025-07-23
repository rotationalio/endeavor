package sqlite_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListModelResults() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List all model results with a default cursor
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

		page, err := s.store.ListGenerations(ctx, runID, cursor)
		require.NoError(err, "failed to list model results")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.Generations, 2, "expected 2 model results, have the fixtures changed?")

		// Should be no next page cursor since all results fit on one page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.Nil(page.NextPage, "expected no next page cursor")
		for _, result := range page.Generations {
			require.NotEmpty(result.ID, "model result ID should not be empty")
			require.NotEmpty(result.ModelID, "model result model ID should not be empty")
			require.NotZero(result.Created, "model result created time should not be zero")
			require.NotZero(result.Modified, "model result modified time should not be zero")
		}

		// Ensure that model parameters are correctly deserialized
		expectedParams := models.ModelParameters{
			"temperature": 0.7,
		}
		require.Equal(expectedParams, page.Generations[0].ModelParams, "incorrect model parameters retrieved for model result")
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List model results, one per page
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)

		page, err := s.store.ListGenerations(ctx, runID, cursor)
		require.NoError(err, "failed to list model results with pagination")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.Generations, 1, "expected 1 model result on this page")

		// Ensure the first result is returned
		firstResult := page.Generations[0]
		require.NotEmpty(firstResult.ID, "model result ID should not be empty")
		require.NotEmpty(firstResult.ModelID, "model result model ID should not be empty")

		// Pagination cursor should be set for the next page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.NotNil(page.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListGenerations(ctx, runID, page.NextPage)
		require.NoError(err, "failed to list model results with next page cursor")
		require.NotNil(nextPage, "returned next page should not be nil")
		require.Len(nextPage.Generations, 1, "expected 1 model result on the next page")
		require.NotNil(nextPage.PrevPage, "expected a previous page cursor")
		require.Nil(nextPage.NextPage, "expected no more pages")
		require.NotEqual(firstResult.ID, nextPage.Generations[0].ID, "next page should have a different model result")

		// Fetch the previous page
		prevPage, err := s.store.ListGenerations(ctx, runID, nextPage.PrevPage)
		require.NoError(err, "failed to list model results with previous page cursor")
		require.NotNil(prevPage, "returned previous page should not be nil")
		require.Len(prevPage.Generations, 1, "expected 1 model result on the previous page")
		require.Equal(firstResult.ID, prevPage.Generations[0].ID, "previous page should return the first model result")
		require.Nil(prevPage.PrevPage, "expected no previous page cursor for the first page")
		require.NotEmpty(prevPage.NextPage, "expected a next page cursor for the first page")
	})

	s.T().Run("FilterByClassID", func(t *testing.T) {
		// List model results filtered by class ID
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

		page, err := s.store.ListGenerations(ctx, runID, cursor)
		require.NoError(err, "failed to list model results with class ID filter")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.Generations, 1, "expected 1 model result for the specified class ID")
	})
}

func (s *storeTestSuite) TestGetModelResult() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Retrieve a model result by ID
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2c")
		result, err := s.store.GetGeneration(ctx, id)
		require.NoError(err, "failed to get model result")
		require.NotNil(result, "expected model result to be non-nil")
		require.Equal(id, result.ID, "model result ID should match")
		require.NotEmpty(result.ModelID, "model result model ID should not be empty")
		require.NotZero(result.Created, "model result created time should not be zero")
		require.NotZero(result.Modified, "model result modified time should not be zero")

		// Ensure that model parameters are correctly deserialized
		expectedParams := models.ModelParameters{
			"temperature": 0.7,
		}
		require.Equal(expectedParams, result.ModelParams, "incorrect model parameters retrieved for model result")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to get a non-existent model result
		result, err := s.store.GetGeneration(ctx, ulid.Make())
		require.Error(err, "expected error when getting non-existent model result")
		require.Nil(result, "expected model result to be nil for non-existent ID")
		require.ErrorIs(err, errors.ErrNotFound, "error should be ErrNotFound for non-existent model result")
	})
}

func (s *storeTestSuite) TestCreateModelResult() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new model result
		result := &models.Generation{
			ModelID: mustParseHexULID("01972313ec9ed6314092481f2ecab12e"),
			ModelParams: models.ModelParameters{
				"temperature": 0.5,
			},
		}

		err := s.store.CreateGeneration(ctx, result)
		require.NoError(err, "failed to create model result")

		// Verify the created model result
		fetchedResult, err := s.store.GetGeneration(ctx, result.ID)
		require.NoError(err, "failed to get created model result")
		require.Equal(result.ID, fetchedResult.ID, "model result ID should match")
		require.Equal(result.ModelID, fetchedResult.ModelID, "model result model ID should match")
		require.Equal(result.ModelParams, fetchedResult.ModelParams, "model result parameters should match")
		require.NotZero(fetchedResult.Created, "model result created time should not be zero")
		require.NotZero(fetchedResult.Modified, "model result modified time should not be zero")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		result := &models.Generation{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateGeneration(ctx, result)
		require.ErrorIs(err, errors.ErrIDOnCreate, "expected error when creating model result with ID")
	})
}

func (s *storeTestSuite) TestUpdateModelResult() {
	s.T().Skip("Skipping test due to model refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Update an existing model result
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2c")
		result, err := s.store.GetGeneration(ctx, id)
		require.NoError(err, "failed to get model result for update")
		require.NotNil(result, "model result should not be nil")

		// Modify the status and output
		result.Output = "This is the generated output from the model."

		err = s.store.UpdateGeneration(ctx, result)
		require.NoError(err, "failed to update model result")

		// Verify the updated model result
		updatedResult, err := s.store.GetGeneration(ctx, id)
		require.NoError(err, "failed to get updated model result")
		require.Equal(result.Output, updatedResult.Output, "model result output should be updated")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to update a non-existent model result
		result := &models.Generation{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.UpdateGeneration(ctx, result)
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
		err := s.store.DeleteGeneration(ctx, id)
		require.NoError(err, "failed to delete model result")

		// Verify the model result is deleted
		result, err := s.store.GetGeneration(ctx, id)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for deleted model result")
		require.Nil(result, "model result should be nil after deletion")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to delete a non-existent model result
		id := mustParseHexULID("01972313ec9ed59b190c48c5dab15b2d")
		err := s.store.DeleteGeneration(ctx, id)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for non-existent model result")
	})
}
