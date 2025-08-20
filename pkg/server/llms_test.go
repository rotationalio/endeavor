package server_test

import (
	"context"
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListModels() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Model fixtures for the database
	llms := []*models.LLM{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    "https://api.google.com/gemini",
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JXDSNSCA05N86WEC8S8TB5QZ"),
			},
			Name:        "Claude Opus",
			Description: "A large language model by Anthropic",
			Provider:    "anthropic",
			Endpoint:    "https://api.anthropic.com/claude",
		},
	}

	mock := s.getMockStore()
	for _, m := range llms {
		mock.SetLLMFixture(m)
	}

	s.Run("BadToken", func() {
		query := &api.LLMListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListLLMs(ctx, query)
		s.Error(err, "expected error for bad page token")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("DefaultCursor", func() {
		// Make a request with the default cursor
		rep, err := s.client.ListLLMs(ctx, nil)
		s.NoError(err, "expected no error when listing models with default cursor")
		s.Len(rep.LLMs, 2, "expected two models in the response")
		for i, m := range rep.LLMs {
			s.Equal(llms[i].ID, m.ID, "expected model ID to match fixture")
			s.Equal(llms[i].Name, m.Name, "expected model name to match fixture")
			s.Equal(llms[i].Description, m.Description, "expected model description to match fixture")
			s.Equal(llms[i].Provider, m.Provider, "expected model provider to match fixture")
			s.Equal(llms[i].Endpoint, m.Endpoint, "expected model endpoint to match fixture")
		}
	})

	s.Run("SinglePageResponse", func() {
		// Make a request with the default cursor
		query := &api.LLMListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListLLMs(ctx, query)
		s.NoError(err, "expected no error when listing models with single page response")

		s.Len(rep.LLMs, 2, "expected two models in the response")
		s.Empty(rep.Page.NextPageToken, "expected no next page token in the response")
		s.Empty(rep.Page.PrevPageToken, "expected no previous page token in the response")
	})

	s.Run("MultiplePageResponse", func() {
		// Make a request with a page size of 1 to force multiple pages
		query := &api.LLMListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListLLMs(ctx, query)
		s.NoError(err, "expected no error when listing models with multiple page response")

		s.Len(rep.LLMs, 1, "expected one model in the response")
		s.NotEmpty(rep.Page.NextPageToken, "expected next page token in the response")

		// Now request the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListLLMs(ctx, query)
		s.NoError(err, "expected no error when listing models with next page token")
		s.Len(rep2.LLMs, 1, "expected one model in the response")
		s.Empty(rep2.Page.NextPageToken, "expected no next page token in the response")
		s.NotEmpty(rep2.Page.PrevPageToken, "expected previous page token in the response")

		// Request the previous page using the previous page token
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListLLMs(ctx, query)
		s.NoError(err, "expected no error when listing models with previous page token")
		s.Len(rep3.LLMs, 1, "expected one model in the response")
		s.Equal(llms[0].ID, rep3.LLMs[0].ID, "expected model ID to match first model in fixtures")
		s.Equal(llms[0].Name, rep3.LLMs[0].Name, "expected model name to match first model in fixtures")
		s.NotEmpty(rep3.Page.NextPageToken, "expected next page token in the response")
		s.Empty(rep3.Page.PrevPageToken, "expected no prev page token in the response")
	})
}

func (s *serverTestSuite) TestCreateModel() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("ValidModel", func() {
		defer s.resetStore()

		request := &api.LLM{
			Name:          "Gemini 2.5",
			Description:   "A large language model by Google",
			Provider:      "google",
			Endpoint:      "https://api.google.com/gemini",
			NumParameters: "100B",
			VocabSize:     "1M",
			ContextSize:   "8K",
			Slug:          "google/gemini-2-5",
		}
		model, err := s.client.CreateLLM(ctx, request)
		s.NoError(err, "expected no error when creating model")
		s.NotNil(model, "expected model to be returned")
		s.Equal(request.Name, model.Name, "expected model name to match request")
		s.Equal(request.Description, model.Description, "expected model description to match request")
		s.Equal(request.Provider, model.Provider, "expected model provider to match request")
		s.Equal(request.Endpoint, model.Endpoint, "expected model endpoint to match request")
		s.Equal(request.NumParameters, model.NumParameters, "expected model num_parameters to match request")
		s.Equal(request.VocabSize, model.VocabSize, "expected model vocab_size to match request")
		s.Equal(request.ContextSize, model.ContextSize, "expected model context_size to match request")
		s.NotEmpty(model.ID, "expected model ID to be generated")

		// Test case should be created in the store
		created, err := s.getMockStore().GetLLM(ctx, model.ID)
		s.NoError(err, "expected no error when getting model from store")
		s.NotNil(created, "expected model to be found in store")
		s.Equal(request.Name, created.Name, "expected model name to match request in store")
		s.Equal(request.Description, created.Description, "expected model description to match request in store")
		s.Equal(request.Provider, created.Provider, "expected model provider to match request in store")
	})

	s.Run("MissingSlug", func() {
		request := &api.LLM{
			Description: "A large language model by Google",
			Provider:    "google",
		}
		_, err := s.client.CreateLLM(ctx, request)
		s.Error(err, "expected error when creating model with missing slug")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})
}

func (s *serverTestSuite) TestGetModel() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.Run("ModelExists", func() {
		defer s.resetStore()

		// Set up a model fixture in the mock store
		model := &models.LLM{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    "https://api.google.com/gemini",
		}
		mock.SetLLMFixture(model)

		// Fetch the model using the client
		rep, err := s.client.GetLLM(ctx, model.ID)
		s.NoError(err, "expected no error when getting existing model")
		s.NotNil(rep, "expected model to be returned")
		s.Equal(model.ID, rep.ID, "expected model ID to match fixture")
		s.Equal(model.Name, rep.Name, "expected model name to match fixture")
		s.Equal(model.Description, rep.Description, "expected model description to match fixture")
		s.Equal(model.Provider, rep.Provider, "expected model provider to match fixture")
		s.Equal(model.Endpoint, rep.Endpoint, "expected model endpoint to match fixture")
	})

	s.Run("NotFound", func() {
		_, err := s.client.GetLLM(ctx, ulid.Make())
		s.Error(err, "expected error when getting non-existent model")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateModel() {
	s.T().Skip("skipping test due to store refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.LLM{
		Name:        "Updated Gemini 2.5",
		Description: "An updated large language model by Google",
		Provider:    "google",
		Endpoint:    "https://api.google.com/gemini",
		Slug:        "google/updated-gemini-2-5",
	}

	mock := s.getMockStore()

	s.Run("ModelExists", func() {
		defer s.resetStore()

		// Set up a model fixture in the mock store
		model := &models.LLM{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    "https://api.google.com/gemini",
		}
		mock.SetLLMFixture(model)

		// Update the model using the client
		update.ID = model.ID
		rep, err := s.client.UpdateLLM(ctx, update)
		s.NoError(err, "expected no error when updating existing model")
		s.NotNil(rep, "expected updated model to be returned")
		s.Equal(update.ID, rep.ID, "expected model ID to match update request")
		s.Equal(update.Name, rep.Name, "expected updated model name to match request")
		s.Equal(update.Description, rep.Description, "expected updated model description to match request")
		s.Equal(update.Provider, rep.Provider, "expected updated model provider to match request")
		s.Equal(update.Endpoint, rep.Endpoint, "expected updated model endpoint to match request")

		// Verify the model was updated in the store
		storedModel, err := s.getMockStore().GetLLM(ctx, model.ID)
		s.NoError(err, "expected no error when getting updated model from store")
		s.Equal(update.Name, storedModel.Name, "expected stored model name to match update")
		s.Equal(update.Description, storedModel.Description, "expected stored model description to match update")
	})

	s.Run("MissingSlug", func() {
		_, err := s.client.UpdateLLM(ctx, &api.LLM{
			ID:          ulid.Make(),
			Description: "A large language model by Google",
			Provider:    "google",
		})
		s.Error(err, "expected error when updating model with missing slug")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("NotFound", func() {
		update.ID = ulid.Make()
		_, err := s.client.UpdateLLM(ctx, update)
		s.Error(err, "expected error when updating non-existent model")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteModel() {
	s.T().Skip("skipping test due to store refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.Run("ModelExists", func() {
		defer s.resetStore()

		// Set up a model fixture in the mock store
		model := &models.LLM{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Gemini 2.5",
			Description: "A large language model by Google",
			Provider:    "google",
			Endpoint:    "https://api.google.com/gemini",
		}
		mock.SetLLMFixture(model)

		// Delete the model using the client
		err := s.client.DeleteLLM(ctx, model.ID)
		s.NoError(err, "expected no error when deleting existing model")

		// Verify the model was deleted from the store
		_, err = s.getMockStore().GetLLM(ctx, model.ID)
		s.Error(err, "expected error when getting deleted model from store")
	})

	s.Run("NotFound", func() {
		err := s.client.DeleteLLM(ctx, ulid.Make())
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}
