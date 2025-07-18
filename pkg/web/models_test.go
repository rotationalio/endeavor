package web_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListModels() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Model fixtures for the database
	llms := []*models.Model{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    models.NullString("https://api.google.com/gemini"),
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JXDSNSCA05N86WEC8S8TB5QZ"),
			},
			Name:        "Claude Opus",
			Description: "A large language model by Anthropic",
			Provider:    "anthropic",
			Endpoint:    models.NullString("https://api.anthropic.com/claude"),
		},
	}

	mock := s.getMockStore()
	for _, m := range llms {
		mock.SetModelFixture(m)
	}

	s.T().Run("BadToken", func(t *testing.T) {
		query := &api.ModelListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListModels(ctx, query)
		require.Error(t, err, "expected error for bad page token")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// Make a request with the default cursor
		rep, err := s.client.ListModels(ctx, nil)
		require.NoError(t, err, "expected no error when listing models with default cursor")
		require.Len(t, rep.Models, 2, "expected two models in the response")
		for i, m := range rep.Models {
			require.Equal(t, llms[i].ID, m.ID, "expected model ID to match fixture")
			require.Equal(t, llms[i].Name, m.Name, "expected model name to match fixture")
			require.Equal(t, llms[i].Description, m.Description, "expected model description to match fixture")
			require.Equal(t, llms[i].Provider, m.Provider, "expected model provider to match fixture")
			require.Equal(t, llms[i].Endpoint.String, m.Endpoint, "expected model endpoint to match fixture")
		}
	})

	s.T().Run("SinglePageResponse", func(t *testing.T) {
		// Make a request with the default cursor
		query := &api.ModelListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListModels(ctx, query)
		require.NoError(t, err, "expected no error when listing models with single page response")

		require.Len(t, rep.Models, 2, "expected two models in the response")
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token in the response")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token in the response")
	})

	s.T().Run("MultiplePageResponse", func(t *testing.T) {
		// Make a request with a page size of 1 to force multiple pages
		query := &api.ModelListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListModels(ctx, query)
		require.NoError(t, err, "expected no error when listing models with multiple page response")

		require.Len(t, rep.Models, 1, "expected one model in the response")
		require.NotEmpty(t, rep.Page.NextPageToken, "expected next page token in the response")

		// Now request the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListModels(ctx, query)
		require.NoError(t, err, "expected no error when listing models with next page token")
		require.Len(t, rep2.Models, 1, "expected one model in the response")
		require.Empty(t, rep2.Page.NextPageToken, "expected no next page token in the response")
		require.NotEmpty(t, rep2.Page.PrevPageToken, "expected previous page token in the response")

		// Request the previous page using the previous page token
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListModels(ctx, query)
		require.NoError(t, err, "expected no error when listing models with previous page token")
		require.Len(t, rep3.Models, 1, "expected one model in the response")
		require.Equal(t, llms[0].ID, rep3.Models[0].ID, "expected model ID to match first model in fixtures")
		require.Equal(t, llms[0].Name, rep3.Models[0].Name, "expected model name to match first model in fixtures")
		require.NotEmpty(t, rep3.Page.NextPageToken, "expected next page token in the response")
		require.Empty(t, rep3.Page.PrevPageToken, "expected no prev page token in the response")
	})
}

func (s *serverTestSuite) TestCreateModel() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.T().Run("ValidModel", func(t *testing.T) {
		defer s.resetStore()

		request := &api.Model{
			Name:          "Gemini 2.5",
			Description:   "A large language model by Google",
			Provider:      "google",
			Endpoint:      "https://api.google.com/gemini",
			NumParameters: "100B",
			VocabSize:     "1M",
			ContextSize:   "8K",
			Slug:          "google/gemini-2-5",
		}
		model, err := s.client.CreateModel(ctx, request)
		require.NoError(t, err, "expected no error when creating model")
		require.NotNil(t, model, "expected model to be returned")
		require.Equal(t, request.Name, model.Name, "expected model name to match request")
		require.Equal(t, request.Description, model.Description, "expected model description to match request")
		require.Equal(t, request.Provider, model.Provider, "expected model provider to match request")
		require.Equal(t, request.Endpoint, model.Endpoint, "expected model endpoint to match request")
		require.Equal(t, request.NumParameters, model.NumParameters, "expected model num_parameters to match request")
		require.Equal(t, request.VocabSize, model.VocabSize, "expected model vocab_size to match request")
		require.Equal(t, request.ContextSize, model.ContextSize, "expected model context_size to match request")
		require.NotEmpty(t, model.ID, "expected model ID to be generated")

		// Test case should be created in the store
		created, err := s.getMockStore().GetModel(ctx, model.ID)
		require.NoError(t, err, "expected no error when getting model from store")
		require.NotNil(t, created, "expected model to be found in store")
		require.Equal(t, request.Name, created.Name, "expected model name to match request in store")
		require.Equal(t, request.Description, created.Description, "expected model description to match request in store")
		require.Equal(t, request.Provider, created.Provider, "expected model provider to match request in store")
		require.Equal(t, request.Endpoint, created.Endpoint.String, "expected model endpoint to match request in store")
		require.Equal(t, request.NumParameters, created.NumParameters.String, "expected model num_parameters to match request in store")
		require.Equal(t, request.VocabSize, created.VocabSize.String, "expected model vocab_size to match request in store")
		require.Equal(t, request.ContextSize, created.ContextSize.String, "expected model context_size to match request in store")
	})

	s.T().Run("MissingSlug", func(t *testing.T) {
		request := &api.Model{
			Description: "A large language model by Google",
			Provider:    "google",
		}
		_, err := s.client.CreateModel(ctx, request)
		require.Error(t, err, "expected error when creating model with missing slug")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})
}

func (s *serverTestSuite) TestGetModel() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.T().Run("ModelExists", func(t *testing.T) {
		defer s.resetStore()

		// Set up a model fixture in the mock store
		model := &models.Model{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    models.NullString("https://api.google.com/gemini"),
		}
		mock.SetModelFixture(model)

		// Fetch the model using the client
		rep, err := s.client.GetModel(ctx, model.ID)
		require.NoError(t, err, "expected no error when getting existing model")
		require.NotNil(t, rep, "expected model to be returned")
		require.Equal(t, model.ID, rep.ID, "expected model ID to match fixture")
		require.Equal(t, model.Name, rep.Name, "expected model name to match fixture")
		require.Equal(t, model.Description, rep.Description, "expected model description to match fixture")
		require.Equal(t, model.Provider, rep.Provider, "expected model provider to match fixture")
		require.Equal(t, model.Endpoint.String, rep.Endpoint, "expected model endpoint to match fixture")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.GetModel(ctx, ulid.Make())
		require.Error(t, err, "expected error when getting non-existent model")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateModel() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.Model{
		Name:        "Updated Gemini 2.5",
		Description: "An updated large language model by Google",
		Provider:    "google",
		Endpoint:    "https://api.google.com/gemini",
		Slug:        "google/updated-gemini-2-5",
	}

	mock := s.getMockStore()

	s.T().Run("ModelExists", func(t *testing.T) {
		defer s.resetStore()

		// Set up a model fixture in the mock store
		model := &models.Model{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    models.NullString("https://api.google.com/gemini"),
		}
		mock.SetModelFixture(model)

		// Update the model using the client
		update.ID = model.ID
		rep, err := s.client.UpdateModel(ctx, update)
		require.NoError(t, err, "expected no error when updating existing model")
		require.NotNil(t, rep, "expected updated model to be returned")
		require.Equal(t, update.ID, rep.ID, "expected model ID to match update request")
		require.Equal(t, update.Name, rep.Name, "expected updated model name to match request")
		require.Equal(t, update.Description, rep.Description, "expected updated model description to match request")
		require.Equal(t, update.Provider, rep.Provider, "expected updated model provider to match request")
		require.Equal(t, update.Endpoint, rep.Endpoint, "expected updated model endpoint to match request")

		// Verify the model was updated in the store
		storedModel, err := s.getMockStore().GetModel(ctx, model.ID)
		require.NoError(t, err, "expected no error when getting updated model from store")
		require.Equal(t, update.Name, storedModel.Name, "expected stored model name to match update")
		require.Equal(t, update.Description, storedModel.Description, "expected stored model description to match update")
	})

	s.T().Run("MissingSlug", func(t *testing.T) {
		_, err := s.client.UpdateModel(ctx, &api.Model{
			ID:          ulid.Make(),
			Description: "A large language model by Google",
			Provider:    "google",
		})
		require.Error(t, err, "expected error when updating model with missing slug")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("NotFound", func(t *testing.T) {
		update.ID = ulid.Make()
		_, err := s.client.UpdateModel(ctx, update)
		require.Error(t, err, "expected error when updating non-existent model")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteModel() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.T().Run("ModelExists", func(t *testing.T) {
		defer s.resetStore()

		// Set up a model fixture in the mock store
		model := &models.Model{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    models.NullString("https://api.google.com/gemini"),
		}
		mock.SetModelFixture(model)

		// Delete the model using the client
		err := s.client.DeleteModel(ctx, model.ID)
		require.NoError(t, err, "expected no error when deleting existing model")

		// Verify the model was deleted from the store
		_, err = s.getMockStore().GetModel(ctx, model.ID)
		require.Error(t, err, "expected error when getting deleted model from store")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		err := s.client.DeleteModel(ctx, ulid.Make())
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}
