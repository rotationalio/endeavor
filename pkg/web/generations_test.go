package web_test

import (
	"context"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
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
		mock.SetModelResultFixture(result)
	}

	s.T().Run("NoModelResults", func(t *testing.T) {
		rep, err := s.client.ListGenerations(ctx, ulid.Make(), nil)
		require.NoError(t, err, "could not list model results")
		require.Empty(t, rep.Generations, "expected no model results")
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// Make a request to list model results
		rep, err := s.client.ListGenerations(ctx, run.ID, nil)
		require.NoError(t, err, "could not list model results")
		require.Len(t, rep.Generations, 3, "expected 3 model results")
		for _, result := range rep.Generations {
			require.NotEmpty(t, result.ID, "model result ID should not be empty")
			require.Equal(t, llm.Name, result.ModelInfo.Name, "wrong model name returned")
			require.Equal(t, llm.Provider, result.ModelInfo.Provider, "wrong model provider returned")
			require.NotEmpty(t, result.RenderedPrompt, "rendered prompt should not be empty")
			require.NotEmpty(t, result.ModelParameters, "model parameters should not be empty")
		}
		require.Empty(t, rep.Page.NextPageToken, "should not return a next page token")
		require.Empty(t, rep.Page.PrevPageToken, "should not return a previous page token")
	})

	s.T().Run("SinglePageResponse", func(t *testing.T) {
		query := &api.GenerationtListQuery{
			PageQuery: api.PageQuery{
				PageSize: 3,
			},
		}
		rep, err := s.client.ListGenerations(ctx, run.ID, query)
		require.NoError(t, err, "could not list model results")
		require.Len(t, rep.Generations, 3, "expected 3 model results")
		require.Empty(t, rep.Page.NextPageToken, "should not return a next page token")
		require.Empty(t, rep.Page.PrevPageToken, "should not return a previous page token")
	})

	s.T().Run("MultiplePageResponse", func(t *testing.T) {
		query := &api.GenerationtListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListGenerations(ctx, run.ID, query)
		require.NoError(t, err, "could not list model results")
		require.Len(t, rep.Generations, 2, "expected 2 model results on first page")
		require.NotEmpty(t, rep.Page.NextPageToken, "should return a next page token")
		require.Empty(t, rep.Page.PrevPageToken, "should not return a previous page token")

		// Fetch the next page using the next page token
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListGenerations(ctx, run.ID, query)
		require.NoError(t, err, "could not list model results on second page")
		require.Len(t, rep2.Generations, 1, "expected 1 model result on second page")
		require.Empty(t, rep2.Page.NextPageToken, "should not return a next page token on last page")
		require.NotEmpty(t, rep2.Page.PrevPageToken, "should return a previous page token")

		// Request the previous page using the previous page token
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListGenerations(ctx, run.ID, query)
		require.NoError(t, err, "could not list model results on previous page")
		require.Len(t, rep3.Generations, 2, "expected 2 model results on previous page")
		require.Equal(t, rep.Generations[1].ID, rep3.Generations[0].ID, "first in the page should be the second result")
		require.NotEmpty(t, rep3.Page.NextPageToken, "should return a next page token on previous page")
		require.Empty(t, rep3.Page.PrevPageToken, "should not return a previous page token on first page")
	})
}

func (s *serverTestSuite) TestGetGeneration() {
	s.T().Run("Success", func(t *testing.T) {
		// Test retrieving a generation by ID
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Test retrieving a generation that does not exist
	})
}

func (s *serverTestSuite) TestUpdateGeneration() {
	s.T().Run("Success", func(t *testing.T) {
		// Test updating a generation successfully
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Test updating a generation that does not exist
	})

	s.T().Run("InvalidUpdate", func(t *testing.T) {
		// Test updating a generation with invalid data
	})
}
