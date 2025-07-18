package sqlite_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListModels() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List models with default cursor
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)
		page, err := s.store.ListModels(ctx, cursor)
		require.NoError(err, "failed to list models")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.Models, 2, "expected 2 models, have the fixtures changed?")

		// Pagination cursor should not be set since all results are returned
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.Nil(page.NextPage, "expected no next page cursor")
		for _, model := range page.Models {
			require.NotEmpty(model.ID, "model ID should not be empty")
			require.NotEmpty(model.Name, "model name should not be empty")
			require.NotEmpty(model.Description, "model description should not be empty")
			require.NotEmpty(model.Provider, "model provider should not be empty")
			require.NotZero(model.Created, "model created time should not be zero")
			require.NotZero(model.Modified, "model modified time should not be zero")
		}
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List models with pagination, one per page
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)
		page, err := s.store.ListModels(ctx, cursor)
		require.NoError(err, "failed to list models with pagination")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.Models, 1, "expected 1 model per page")

		// Check the first model
		model := page.Models[0]
		require.NotEmpty(model.ID, "model ID should not be empty")
		require.NotEmpty(model.Name, "model name should not be empty")
		require.NotEmpty(model.Description, "model description should not be empty")
		require.NotEmpty(model.Provider, "model provider should not be empty")
		require.NotZero(model.Created, "model created time should not be zero")
		require.NotZero(model.Modified, "model modified time should not be zero")

		// Pagination cursor should be set for the next page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.NotNil(page.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListModels(ctx, page.NextPage)
		require.NoError(err, "failed to list models for next page")
		require.Len(nextPage.Models, 1, "expected 1 model on next page")
		require.NotNil(nextPage.PrevPage, "expected a previous page cursor")
		require.Nil(nextPage.NextPage, "expected no more pages")
		require.NotEqual(model.ID, nextPage.Models[0].ID, "next page should have a different model")

		// Fetch the previous page
		prevPage, err := s.store.ListModels(ctx, nextPage.PrevPage)
		require.NoError(err, "failed to list models for previous page")
		require.NotNil(prevPage, "returned previous page should not be nil")
		require.Len(prevPage.Models, 1, "expected 1 model on previous page")
		require.Equal(model.ID, prevPage.Models[0].ID, "previous page should have the same model as the first page")
		require.Nil(prevPage.PrevPage, "expected no prev page cursor since we are back to the first page")
		require.NotNil(prevPage.NextPage, "expected a next page cursor for the first page")
	})
}

func (s *storeTestSuite) TestGetModel() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Get a specific model by ID
		modelID := mustParseHexULID("01972313ec9ed6314092481f2ecab12e")
		model, err := s.store.GetModel(ctx, modelID)
		require.NoError(err, "failed to get model by ID")
		require.NotNil(model, "returned model should not be nil")

		// Validate model fields
		require.Equal(modelID, model.ID, "model ID should match requested ID")
		require.NotEmpty(model.Name, "model name should not be empty")
		require.NotEmpty(model.Description, "model description should not be empty")
		require.NotEmpty(model.Provider, "model provider should not be empty")
		require.NotZero(model.Created, "model created time should not be zero")
		require.NotZero(model.Modified, "model modified time should not be zero")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to get a non-existent model
		_, err := s.store.GetModel(ctx, ulid.Make())
		require.Error(err, "should return an error for non-existent model")
	})
}

func (s *storeTestSuite) TestCreateModel() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new model
		model := &models.Model{
			Name:        "Test Model",
			Description: "A model for testing",
			Provider:    "Test Provider",
			Slug:        "test-model",
		}

		err := s.store.CreateModel(ctx, model)
		require.NoError(err, "failed to create model")
		require.NotNil(model, "created model should not be nil")

		// Ensure the model was actually created
		retrieved, err := s.store.GetModel(ctx, model.ID)
		require.NoError(err, "failed to retrieve created model")
		require.NotNil(retrieved, "retrieved model should not be nil")
		require.Equal(model.ID, retrieved.ID, "retrieved model ID should match created model ID")
		require.Equal(model.Name, retrieved.Name, "model name should match")
		require.Equal(model.Description, retrieved.Description, "model description should match")
		require.Equal(model.Provider, retrieved.Provider, "model provider should match")
		require.NotZero(model.Created, "model created time should not be zero")
		require.NotZero(model.Modified, "model modified time should not be zero")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		model := &models.Model{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateModel(ctx, model)
		require.ErrorIs(err, errors.ErrIDOnCreate, "ID should not be allowed on create")
	})
}

func (s *storeTestSuite) TestUpdateModel() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Update a model in the store
		modelID := mustParseHexULID("01972313ec9ed6314092481f2ecab12e")
		model, err := s.store.GetModel(ctx, modelID)
		require.NoError(err, "failed to retrieve model for update")
		require.NotNil(model, "model should not be nil")

		model.Endpoint.String = "https://api.myprovider.com/v1/models"
		err = s.store.UpdateModel(ctx, model)
		require.NoError(err, "failed to update model")

		// Retrieve the updated model
		retrieved, err := s.store.GetModel(ctx, model.ID)
		require.NoError(err, "failed to retrieve updated model")
		require.NotNil(retrieved, "retrieved model should not be nil")
		require.Equal(model.ID, retrieved.ID, "retrieved model ID should match")
		require.Equal(model.Name, retrieved.Name, "model name should match after update")
		require.Equal(model.Description, retrieved.Description, "model description should match after update")
		require.Equal(model.Provider, retrieved.Provider, "model provider should match after update")
		require.Equal(model.Endpoint.String, retrieved.Endpoint.String, "model endpoint should match after update")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to update a non-existent model
		model := &models.Model{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}
		err := s.store.UpdateModel(ctx, model)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestDeleteModel() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DeleteModel", func(t *testing.T) {
		defer s.ResetDB()

		// Delete an existing model
		modelID := mustParseHexULID("01972313ec9ed6314092481f2ecab12e")
		err := s.store.DeleteModel(ctx, modelID)
		require.NoError(err, "failed to delete model")

		// Attempt to retrieve the deleted model
		_, err = s.store.GetModel(ctx, modelID)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for deleted model")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error for a non-existent model
		err := s.store.DeleteModel(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for non-existent model")
	})
}
