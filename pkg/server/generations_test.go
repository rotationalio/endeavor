package server_test

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListModelResults() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Model results fixtures for the database
	results := []*models.Generation{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JY4TDY7FAQ9HF2MM7WMFETDY"),
			},
			ModelParams: models.ModelParameters{
				"temperature": 0.7,
			},
			RenderedPrompt: models.MessagePrompt{
				{
					Role:    enum.RoleTypeUser,
					Content: "What is the capital of France?",
				},
			},
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JY4TE8EVMJ2D1N4ZYY7MGRSM"),
			},
			ModelParams: models.ModelParameters{
				"temperature": 0.5,
			},
			RenderedPrompt: models.MessagePrompt{
				{
					Role:    enum.RoleTypeUser,
					Content: "What is the capital of France?",
				},
			},
			Output: "Paris",
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JY4TFTC40F95FD37AKR27QEW"),
			},
			ModelParams: models.ModelParameters{
				"temperature": 0.9,
			},
			RenderedPrompt: models.MessagePrompt{
				{
					Role:    enum.RoleTypeUser,
					Content: "What is the capital of France?",
				},
			},
		},
	}
	run := &models.Run{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Status: enum.TaskStatusRunning,
	}
	llm := &models.LLM{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "Claude",
		Description: "A large language model",
		Provider:    "Anthropic",
	}

	mock := s.getMockStore()
	for _, result := range results {
		mock.SetGenerationFixture(result)
	}

	s.Run("NoModelResults", func() {
		rep, err := s.client.ListGenerations(ctx, ulid.Make(), nil)
		s.NoError(err, "could not list model results")
		s.Empty(rep.Generations, "expected no model results")
	})

	s.Run("DefaultCursor", func() {
		// Make a request to list model results
		rep, err := s.client.ListGenerations(ctx, run.ID, nil)
		s.NoError(err, "could not list model results")
		s.Len(rep.Generations, 3, "expected 3 model results")
		for _, result := range rep.Generations {
			s.NotEmpty(result.ID, "model result ID should not be empty")
			s.Equal(llm.Name, result.LLM.Name, "wrong model name returned")
			s.Equal(llm.Provider, result.LLM.Provider, "wrong model provider returned")
			s.NotEmpty(result.RenderedPrompt, "rendered prompt should not be empty")
			s.NotEmpty(result.ModelParameters, "model parameters should not be empty")
		}
		s.Empty(rep.Page.NextPageToken, "should not return a next page token")
		s.Empty(rep.Page.PrevPageToken, "should not return a previous page token")
	})

	s.Run("SinglePageResponse", func() {
		query := &api.GenerationtListQuery{
			PageQuery: api.PageQuery{
				PageSize: 3,
			},
		}
		rep, err := s.client.ListGenerations(ctx, run.ID, query)
		s.NoError(err, "could not list model results")
		s.Len(rep.Generations, 3, "expected 3 model results")
		s.Empty(rep.Page.NextPageToken, "should not return a next page token")
		s.Empty(rep.Page.PrevPageToken, "should not return a previous page token")
	})

	s.Run("MultiplePageResponse", func() {
		query := &api.GenerationtListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListGenerations(ctx, run.ID, query)
		s.NoError(err, "could not list model results")
		s.Len(rep.Generations, 2, "expected 2 model results on first page")
		s.NotEmpty(rep.Page.NextPageToken, "should return a next page token")
		s.Empty(rep.Page.PrevPageToken, "should not return a previous page token")

		// Fetch the next page using the next page token
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListGenerations(ctx, run.ID, query)
		s.NoError(err, "could not list model results on second page")
		s.Len(rep2.Generations, 1, "expected 1 model result on second page")
		s.Empty(rep2.Page.NextPageToken, "should not return a next page token on last page")
		s.NotEmpty(rep2.Page.PrevPageToken, "should return a previous page token")

		// Request the previous page using the previous page token
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListGenerations(ctx, run.ID, query)
		s.NoError(err, "could not list model results on previous page")
		s.Len(rep3.Generations, 2, "expected 2 model results on previous page")
		s.Equal(rep.Generations[1].ID, rep3.Generations[0].ID, "first in the page should be the second result")
		s.NotEmpty(rep3.Page.NextPageToken, "should return a next page token on previous page")
		s.Empty(rep3.Page.PrevPageToken, "should not return a previous page token on first page")
	})
}

func (s *serverTestSuite) TestGetGeneration() {
	s.Run("Success", func() {
		// Test retrieving a generation by ID
	})

	s.Run("NotFound", func() {
		// Test retrieving a generation that does not exist
	})
}

func (s *serverTestSuite) TestUpdateGeneration() {
	s.Run("Success", func() {
		// Test updating a generation successfully
	})

	s.Run("NotFound", func() {
		// Test updating a generation that does not exist
	})

	s.Run("InvalidUpdate", func() {
		// Test updating a generation with invalid data
	})
}
