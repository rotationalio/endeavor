package server_test

import (
	"context"
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	ai "go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/pagination"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListRuns() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	runs := []*models.Run{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Status: enum.TaskStatusCompleted,
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Status: enum.TaskStatusFailed,
		},
	}
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
		},
		Name:        "Summary Task",
		Description: "A task for summarization",
	}

	mock := s.getMockStore()

	for _, run := range runs {
		mock.SetRunFixture(run)
	}

	s.Run("NoRuns", func() {
		rep, err := s.client.ListRuns(ctx, ulid.Make(), nil)
		s.NoError(err, "could not list runs")
		s.Empty(rep.Runs, "expected no runs in the response")
	})

	s.Run("BadToken", func() {
		query := &api.RunListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListRuns(ctx, ulid.Make(), query)
		s.Error(err, "expected error when listing runs with bad token")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("DefaultCursor", func() {
		// Make a request with a default cursor
		rep, err := s.client.ListRuns(ctx, task.ID, nil)
		s.NoError(err, "could not list runs with default cursor")
		s.Len(rep.Runs, 2, "expected two runs in the response")
		for i, run := range rep.Runs {
			s.Equal(runs[i].ID, run.ID, "expected run ID to match fixture")
			s.Equal(runs[i].Status.String(), run.Status, "expected run status to match fixture")
		}
		s.Empty(rep.Page.NextPageToken, "expected no next page token in the response")
		s.Empty(rep.Page.PrevPageToken, "expected no previous page token in the response")
	})

	s.Run("SinglePageResponse", func() {
		query := &api.RunListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListRuns(ctx, task.ID, query)
		s.NoError(err, "could not list runs with single page response")
		s.Len(rep.Runs, 2, "expected two runs in the response")
		s.Empty(rep.Page.NextPageToken, "expected no next page token in the response")
		s.Empty(rep.Page.PrevPageToken, "expected no previous page token in the response")
	})

	s.Run("MultiplePageResponse", func() {
		query := &api.RunListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListRuns(ctx, task.ID, query)
		s.NoError(err, "could not list runs with multiple page response")
		s.Len(rep.Runs, 1, "expected one run in the response")
		s.NotEmpty(rep.Page.NextPageToken, "expected next page token in the response")

		// Fetch the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListRuns(ctx, task.ID, query)
		s.NoError(err, "could not list runs with next page token")
		s.Len(rep2.Runs, 1, "expected one run in the second page response")
		s.Empty(rep2.Page.NextPageToken, "expected no next page token on the last page")
		s.NotEmpty(rep2.Page.PrevPageToken, "expected previous page token in the second page response")

		// Fetch the previous page
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListRuns(ctx, task.ID, query)
		s.NoError(err, "could not list runs with previous page token")
		s.Len(rep3.Runs, 1, "expected one run in the previous page response")
		s.Equal(rep.Runs[0].ID, rep3.Runs[0].ID, "expected run ID to match first page response")
		s.NotEmpty(rep3.Page.NextPageToken, "expected a next page token on the first page")
		s.Empty(rep3.Page.PrevPageToken, "expected no previous page token on the first page")
	})
}

func (s *serverTestSuite) TestCreateRun() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	llms := []*models.LLM{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:     "ChatGPT",
			Provider: "OpenAI",
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:     "Claude",
			Provider: "Anthropic",
		},
	}

	templates := []*models.PromptTemplate{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeSystem,
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString,
				},
				{
					Role:    enum.RoleTypeUser,
					Content: "What is the weather like in {{ .City }}?",
					Type:    enum.TemplateFormatGo,
				},
			},
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Generate a weather report for {{ .City }}.",
					Type:    enum.TemplateFormatGo,
				},
			},
		},
	}

	testCases := []*models.TestCase{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			InputContext: &models.TemplateContext{
				User: map[string]any{
					"City": "San Francisco",
				},
			},
			ExpectedOutput: "Sunny with a high of 75°F.",
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			InputContext: &models.TemplateContext{
				User: map[string]any{
					"City": "Minneapolis",
				},
			},
			ExpectedOutput: "Snowy with a high of 30°F.",
		},
	}

	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
		},
		Name:        "Weather Task",
		Description: "A task for generating weather reports",
	}

	mock := s.getMockStore()
	mock.SetTaskFixture(task)
	for _, tc := range testCases {
		mock.SetTestCaseFixture(tc)
	}

	docMock := s.getMockStore()

	inferenceMock := s.getMockInference()
	inferenceMock.SetChatCompleteFunc(func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error) {
		return &ai.ChatResponse{
			Choices: []ai.ChatChoice{
				{
					Message: ai.ChatMessage{
						Role:    enum.RoleTypeAssistant,
						Content: "It's nice outside",
					},
				},
			},
			Usage: ai.Usage{
				InputTokens:    10,
				OutputTokens:   5,
				TotalTokens:    15,
				InferenceStart: time.Now(),
				InferenceEnd:   time.Now().Add(100 * time.Millisecond),
				APICost:        0.001,
				EnergyCost:     0.0001,
			},
		}, nil
	})

	s.Run("ModelExperiment", func() {
		defer s.resetStore()
		defer s.resetTasks()

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID, llms[1].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters:   []map[string]any{},
		}

		rep, err := s.client.CreateRun(ctx, task.ID, req)
		s.NoError(err, "could not create run")
		s.NotNil(rep, "expected run response to be non-nil")

		// Check that the run is in the database
		run, err := s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(rep.ID, run.ID, "expected run ID to match response")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListGenerations(ctx, run.ID, cursor)
		s.NoError(err, "could not list model results for run")
		s.Len(page.Generations, 4, "expected 4 model results in the run")
		for _, result := range page.Generations {
			s.Equal("It's nice outside", result.Output, "wrong model result output")
			s.Equal(int64(10), result.InputTokens, "expected 10 input tokens in model result")
			s.Equal(int64(5), result.OutputTokens, "expected 5 output tokens in model result")
			s.Equal(int64(15), result.TotalTokens, "expected 15 total tokens in model result")
			s.NotEmpty(result.InferenceStart, "expected inference start time to be set")
			s.Greater(result.Latency, 0, "expected inference end time to be after start time")
			s.Greater(result.APICost, 0.0, "expected API cost to be greater than 0")
			s.Greater(result.EnergyCost, 0.0, "expected energy cost to be greater than 0")
		}
	})

	s.Run("PromptEngineeringExperiment", func() {
		defer s.resetStore()
		defer s.resetTasks()

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID, templates[1].ID},
			ModelParameters:   []map[string]any{},
		}
		rep, err := s.client.CreateRun(ctx, task.ID, req)
		s.NoError(err, "could not create run")
		s.NotNil(rep, "expected run response to be non-nil")

		// Check that the run is in the database
		run, err := s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(rep.ID, run.ID, "expected run ID to match response")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListGenerations(ctx, run.ID, cursor)
		s.NoError(err, "could not list model results for run")
		s.Len(page.Generations, 4, "expected 4 model results in the run")
		for _, result := range page.Generations {
			s.Equal("It's nice outside", result.Output, "wrong model result output")
		}
	})

	s.Run("ParameterTuningExperiment", func() {
		defer s.resetStore()
		defer s.resetTasks()

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters: []map[string]any{
				{"temperature": 0.5},
				{"temperature": 0.7},
				{"temperature": 0.9},
			},
		}
		rep, err := s.client.CreateRun(ctx, task.ID, req)
		s.NoError(err, "could not create run")
		s.NotNil(rep, "expected run response to be non-nil")

		// Check that the run is in the database
		run, err := s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(rep.ID, run.ID, "expected run ID to match response")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListGenerations(ctx, run.ID, cursor)
		s.NoError(err, "could not list model results for run")
		s.Len(page.Generations, 6, "expected 6 model results in the run")
		for _, result := range page.Generations {
			s.Equal("It's nice outside", result.Output, "wrong model result output")
		}
	})

	s.Run("RAGExperiment", func() {
		defer s.resetStore()
		defer s.resetTasks()

		// Create a template that uses a document
		docTemplate := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		// Create a document object
		content := []byte("This is a weather report for Minneapolis. It is snowy with a high of 30°F.")
		doc := &models.Document{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Weather Report",
			Description: "Weather report for Minneapolis",
			MimeType:    enum.MimeTypeTextPlain,
			Size:        int64(len(content)),
			Content:     content,
		}
		docMock.SetDocumentFixture(doc)

		// Create a test case with a rendered document
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			InputContext: &models.TemplateContext{
				RAG: map[string]*models.RAGContext{
					"Document": {
						ID: doc.ID,
					},
				},
			},
			ExpectedOutput: "The document is a chilly weather report for Minneapolis",
		}
		mock.SetTestCaseFixture(testCase)

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{docTemplate.ID},
			ModelParameters: []map[string]any{
				{"temperature": 0.5},
				{"temperature": 0.7},
				{"temperature": 0.9},
			},
		}

		rep, err := s.client.CreateRun(ctx, task.ID, req)
		s.NoError(err, "could not create run")
		s.NotNil(rep, "expected run response to be non-nil")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err := s.client.GetRun(ctx, rep.ID)
		s.NoError(err, "could not get created run")
		s.Equal(enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListGenerations(ctx, rep.ID, cursor)
		s.NoError(err, "could not list model results for run")
		s.Len(page.Generations, 3, "expected 3 model results in the run")
		for _, result := range page.Generations {
			s.Equal("It's nice outside", result.Output, "wrong model result output")
		}
	})

	s.Run("InvalidRequest", func() {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make(), ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{ulid.Make(), ulid.Make()},
			ModelParameters:   []map[string]any{},
		}
		_, err := s.client.CreateRun(ctx, task.ID, req)
		s.Error(err, "expected error when creating run with invalid request")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("ModelsNotFound", func() {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make(), ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters:   []map[string]any{},
		}
		_, err := s.client.CreateRun(ctx, task.ID, req)
		s.Error(err, "expected error when creating run with non-existent models")
		s.CheckStatusCode(err, http.StatusNotFound)
	})

	s.Run("NoTestCases", func() {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make(), ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters:   []map[string]any{},
		}
		_, err := s.client.CreateRun(ctx, task.ID, req)
		s.Error(err, "expected error when creating run with no test cases")
		s.CheckStatusCode(err, http.StatusPreconditionFailed)
	})

	s.Run("Inference400Error", func() {
		defer s.resetStore()
		defer s.resetTasks()

		// Simulate a 400 error returned by the inference service
		inferenceMock.SetChatCompleteFunc(func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error) {
			return nil, ai.ErrInsufficientBalance
		})

		// Create a run with valid parameters
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID, templates[1].ID},
			ModelParameters:   []map[string]any{},
		}

		// Create the run
		run, err := s.client.CreateRun(ctx, task.ID, req)
		s.NoError(err, "could not create run with valid parameters")
		s.NotNil(run, "expected run response to be non-nil")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, run.ID)
		s.NoError(err, "could not get created run")
		s.Equal(enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListGenerations(ctx, run.ID, cursor)
		s.NoError(err, "could not list model results for run")
		s.Len(page.Generations, 4, "expected 4 model results for run")
		for _, result := range page.Generations {
			s.Empty(result.Output, "expected no output for failed model results")
		}
	})

	s.Run("Inference500Error", func() {
		defer s.resetStore()
		defer s.resetTasks()

		// Simulate a 500 error returned by the inference service
		inferenceMock.SetChatCompleteFunc(func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error) {
			return nil, ai.ErrNotAvailable
		})

		// Create a run with valid parameters
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID, templates[1].ID},
			ModelParameters:   []map[string]any{},
		}

		// Create the run
		run, err := s.client.CreateRun(ctx, task.ID, req)
		s.NoError(err, "could not create run with valid parameters")
		s.NotNil(run, "expected run response to be non-nil")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, run.ID)
		s.NoError(err, "could not get created run")
		s.Equal(enum.TaskStatusRunning.String(), run.Status, "expected run status to be running")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListGenerations(ctx, run.ID, cursor)
		s.NoError(err, "could not list model results for run")
		s.Len(page.Generations, 4, "expected 4 model results for run")
		for _, result := range page.Generations {
			// TODO: Status does not update after max retries so it will be in the
			// running state for now.
			s.Empty(result.Output, "expected no output for failed model results")
		}
	})
}

func (s *serverTestSuite) TestGetRun() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	run := &models.Run{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
		},
		Status: enum.TaskStatusCompleted,
	}

	mock := s.getMockStore()
	mock.SetRunFixture(run)

	s.Run("Success", func() {
		rep, err := s.client.GetRun(ctx, run.ID)
		s.NoError(err, "could not get run")
		s.Equal(run.ID, rep.ID, "expected run ID to match fixture")
		s.Equal(run.Status.String(), rep.Status, "expected run status to match fixture")
	})

	s.Run("NotFound", func() {
		_, err := s.client.GetRun(ctx, ulid.Make())
		s.Error(err, "expected error when getting run that does not exist")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteRun() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	run := &models.Run{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
		},
		Status: enum.TaskStatusCompleted,
	}

	mock := s.getMockStore()
	mock.SetRunFixture(run)

	s.Run("Success", func() {
		defer s.resetStore()

		err := s.client.DeleteRun(ctx, run.ID)
		s.NoError(err, "could not delete run")

		// Verify the run is deleted
		_, err = s.client.GetRun(ctx, run.ID)
		s.Error(err, "expected error when getting deleted run")
		s.CheckStatusCode(err, http.StatusNotFound)
	})

	s.Run("NotFound", func() {
		err := s.client.DeleteRun(ctx, ulid.Make())
		s.Error(err, "expected error when deleting run that does not exist")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}
