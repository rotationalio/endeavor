package web_test

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/inference"
	ai "github.com/rotationalio/endeavor/pkg/inference/ai"
	"github.com/rotationalio/endeavor/pkg/pagination"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListRuns() {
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
		Type:        enum.TaskSummarization,
	}

	mock := s.getMockStore()
	runs[0].SetResults([]*models.ModelResult{
		{
			Status: enum.TaskStatusCompleted,
		},
		{
			Status: enum.TaskStatusCompleted,
		},
	})
	runs[1].SetResults([]*models.ModelResult{
		{
			Status: enum.TaskStatusCompleted,
		},
		{
			Status: enum.TaskStatusRunning,
		},
	})

	for _, run := range runs {
		run.SetTask(task)
		mock.SetRunFixture(run)
	}

	s.T().Run("NoRuns", func(t *testing.T) {
		rep, err := s.client.ListRuns(ctx, ulid.Make(), nil)
		require.NoError(t, err, "could not list runs")
		require.Empty(t, rep.Runs, "expected no runs in the response")
	})

	s.T().Run("BadToken", func(t *testing.T) {
		query := &api.RunListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListRuns(ctx, ulid.Make(), query)
		require.Error(t, err, "expected error when listing runs with bad token")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// Make a request with a default cursor
		rep, err := s.client.ListRuns(ctx, task.ID, nil)
		require.NoError(t, err, "could not list runs with default cursor")
		require.Len(t, rep.Runs, 2, "expected two runs in the response")
		for i, run := range rep.Runs {
			require.Equal(t, runs[i].ID, run.ID, "expected run ID to match fixture")
			require.Equal(t, runs[i].Status.String(), run.Status, "expected run status to match fixture")
			require.Equal(t, runs[i].NumResults(), run.NumResults, "expected run num_results to match fixture")
		}
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token in the response")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token in the response")
	})

	s.T().Run("SinglePageResponse", func(t *testing.T) {
		query := &api.RunListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListRuns(ctx, task.ID, query)
		require.NoError(t, err, "could not list runs with single page response")
		require.Len(t, rep.Runs, 2, "expected two runs in the response")
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token in the response")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token in the response")
	})

	s.T().Run("MultiplePageResponse", func(t *testing.T) {
		query := &api.RunListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListRuns(ctx, task.ID, query)
		require.NoError(t, err, "could not list runs with multiple page response")
		require.Len(t, rep.Runs, 1, "expected one run in the response")
		require.NotEmpty(t, rep.Page.NextPageToken, "expected next page token in the response")

		// Fetch the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListRuns(ctx, task.ID, query)
		require.NoError(t, err, "could not list runs with next page token")
		require.Len(t, rep2.Runs, 1, "expected one run in the second page response")
		require.Empty(t, rep2.Page.NextPageToken, "expected no next page token on the last page")
		require.NotEmpty(t, rep2.Page.PrevPageToken, "expected previous page token in the second page response")

		// Fetch the previous page
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListRuns(ctx, task.ID, query)
		require.NoError(t, err, "could not list runs with previous page token")
		require.Len(t, rep3.Runs, 1, "expected one run in the previous page response")
		require.Equal(t, rep.Runs[0].ID, rep3.Runs[0].ID, "expected run ID to match first page response")
		require.NotEmpty(t, rep3.Page.NextPageToken, "expected a next page token on the first page")
		require.Empty(t, rep3.Page.PrevPageToken, "expected no previous page token on the first page")
	})
}

func (s *serverTestSuite) TestCreateRun() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	llms := []*models.Model{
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
			Inputs: models.TemplateArgs{
				"City": &models.TypedValue{
					Type:  enum.DataTypeString,
					Value: "San Francisco",
				},
			},
			Output: "Sunny with a high of 75°F.",
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Inputs: models.TemplateArgs{
				"City": &models.TypedValue{
					Type:  enum.DataTypeString,
					Value: "Minneapolis",
				},
			},
			Output: "Snowy with a high of 30°F.",
		},
	}

	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
		},
		Name:        "Weather Task",
		Description: "A task for generating weather reports",
		Type:        enum.TaskQuestionAnswering,
	}

	mock := s.getMockStore()
	mock.SetTaskFixture(task)

	docMock := s.getMockDocumentStore()

	inferenceMock := s.getMockInference()
	inferenceMock.SetChatCompleteFunc(func(ctx context.Context, model string, messages []map[string]string, options map[string]any) (*ai.ChatResponse, error) {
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

	s.T().Run("ModelExperiment", func(t *testing.T) {
		defer s.resetStore()
		defer s.resetTasks()

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID, llms[1].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters:   []map[string]any{},
		}
		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:2], templates[:1], testCases, nil
		})

		rep, err := s.client.CreateRun(ctx, task.ID, req)
		require.NoError(t, err, "could not create run")
		require.NotNil(t, rep, "expected run response to be non-nil")
		require.Equal(t, 4, rep.NumResults, "expected 4 results in the run")

		// Check that the run is in the database
		run, err := s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, rep.ID, run.ID, "expected run ID to match response")
		require.Equal(t, 4, run.NumResults, "expected 4 results in the run")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListModelResults(ctx, run.ID, ulid.Null, cursor)
		require.NoError(t, err, "could not list model results for run")
		require.Len(t, page.ModelResults, 4, "expected 4 model results in the run")
		for _, result := range page.ModelResults {
			require.Equal(t, enum.TaskStatusCompleted.String(), result.Status.String(), "expected model result status to be completed")
			require.Equal(t, "It's nice outside", result.Output.String, "wrong model result output")
			require.Equal(t, int64(10), result.InputTokens.Int64, "expected 10 input tokens in model result")
			require.Equal(t, int64(5), result.OutputTokens.Int64, "expected 5 output tokens in model result")
			require.Equal(t, int64(15), result.TotalTokens.Int64, "expected 15 total tokens in model result")
			require.NotEmpty(t, result.InferenceStart.Time, "expected inference start time to be set")
			require.Greater(t, result.InferenceEnd.Time, result.InferenceStart.Time, "expected inference end time to be after start time")
			require.Greater(t, result.APICost.Float64, 0.0, "expected API cost to be greater than 0")
			require.Greater(t, result.EnergyCost.Float64, 0.0, "expected energy cost to be greater than 0")
		}
	})

	s.T().Run("PromptEngineeringExperiment", func(t *testing.T) {
		defer s.resetStore()
		defer s.resetTasks()

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID, templates[1].ID},
			ModelParameters:   []map[string]any{},
		}
		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:1], templates[:2], testCases, nil
		})
		rep, err := s.client.CreateRun(ctx, task.ID, req)
		require.NoError(t, err, "could not create run")
		require.NotNil(t, rep, "expected run response to be non-nil")
		require.Equal(t, 4, rep.NumResults, "expected 4 results in the run")

		// Check that the run is in the database
		run, err := s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, rep.ID, run.ID, "expected run ID to match response")
		require.Equal(t, 4, run.NumResults, "expected 4 results in the run")
		require.Equal(t, 0, run.NumCompleted, "expected 0 completed results in the run")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListModelResults(ctx, run.ID, ulid.Null, cursor)
		require.NoError(t, err, "could not list model results for run")
		require.Len(t, page.ModelResults, 4, "expected 4 model results in the run")
		for _, result := range page.ModelResults {
			require.Equal(t, enum.TaskStatusCompleted.String(), result.Status.String(), "expected model result status to be completed")
			require.Equal(t, "It's nice outside", result.Output.String, "wrong model result output")
		}
	})

	s.T().Run("ParameterTuningExperiment", func(t *testing.T) {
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
		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:1], templates[:1], testCases, nil
		})
		rep, err := s.client.CreateRun(ctx, task.ID, req)
		require.NoError(t, err, "could not create run")
		require.NotNil(t, rep, "expected run response to be non-nil")
		require.Equal(t, 6, rep.NumResults, "expected 6 results in the run")

		// Check that the run is in the database
		run, err := s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, rep.ID, run.ID, "expected run ID to match response")
		require.Equal(t, 6, run.NumResults, "expected 6 results in the run")
		require.Equal(t, 0, run.NumCompleted, "expected 0 completed results in the run")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListModelResults(ctx, run.ID, ulid.Null, cursor)
		require.NoError(t, err, "could not list model results for run")
		require.Len(t, page.ModelResults, 6, "expected 6 model results in the run")
		for _, result := range page.ModelResults {
			require.Equal(t, enum.TaskStatusCompleted.String(), result.Status.String(), "expected model result status to be completed")
			require.Equal(t, "It's nice outside", result.Output.String, "wrong model result output")
		}
	})

	s.T().Run("RAGExperiment", func(t *testing.T) {
		defer s.resetStore()
		defer s.resetTasks()

		// Create a template that uses a document
		docTemplate := &models.PromptTemplate{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Messages: models.MessageTemplateList{
				{
					Role:    enum.RoleTypeUser,
					Content: "Summarize the following document: {{ .Document }}",
					Type:    enum.TemplateFormatGo,
				},
			},
		}

		// Create a document object
		content := "This is a weather report for Minneapolis. It is snowy with a high of 30°F."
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
			Inputs: models.TemplateArgs{
				"Document": &models.TypedValue{
					Type:  enum.DataTypeDocument,
					Value: doc.ID.String(),
				},
			},
			Output: "The document is a chilly weather report for Minneapolis",
		}

		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{docTemplate.ID},
			ModelParameters: []map[string]any{
				{"temperature": 0.5},
				{"temperature": 0.7},
				{"temperature": 0.9},
			},
		}
		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:1], []*models.PromptTemplate{docTemplate}, []*models.TestCase{testCase}, nil
		})

		rep, err := s.client.CreateRun(ctx, task.ID, req)
		require.NoError(t, err, "could not create run")
		require.NotNil(t, rep, "expected run response to be non-nil")
		require.Equal(t, 3, rep.NumResults, "expected 3 results in the run")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err := s.client.GetRun(ctx, rep.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListModelResults(ctx, rep.ID, ulid.Null, cursor)
		require.NoError(t, err, "could not list model results for run")
		require.Len(t, page.ModelResults, 3, "expected 3 model results in the run")
		for _, result := range page.ModelResults {
			require.Equal(t, enum.TaskStatusCompleted.String(), result.Status.String(), "expected model result status to be completed")
			require.Equal(t, "It's nice outside", result.Output.String, "wrong model result output")
		}
	})

	s.T().Run("InvalidRequest", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make(), ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{ulid.Make(), ulid.Make()},
			ModelParameters:   []map[string]any{},
		}
		_, err := s.client.CreateRun(ctx, task.ID, req)
		require.Error(t, err, "expected error when creating run with invalid request")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("ModelsNotFound", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make(), ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters:   []map[string]any{},
		}
		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return nil, nil, nil, dberr.ErrNotFound
		})
		_, err := s.client.CreateRun(ctx, task.ID, req)
		require.Error(t, err, "expected error when creating run with non-existent models")
		CheckStatusCode(t, err, http.StatusNotFound)
	})

	s.T().Run("NoTestCases", func(t *testing.T) {
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{ulid.Make(), ulid.Make()},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID},
			ModelParameters:   []map[string]any{},
		}
		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:1], templates[:1], nil, nil
		})
		_, err := s.client.CreateRun(ctx, task.ID, req)
		require.Error(t, err, "expected error when creating run with no test cases")
		CheckStatusCode(t, err, http.StatusPreconditionFailed)
	})

	s.T().Run("Inference400Error", func(t *testing.T) {
		defer s.resetStore()
		defer s.resetTasks()

		// Simulate a 400 error returned by the inference service
		inferenceMock.SetChatCompleteFunc(func(ctx context.Context, model string, messages []map[string]string, options map[string]any) (*ai.ChatResponse, error) {
			return nil, inference.ErrInsufficientBalance
		})

		// Create a run with valid parameters
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID, templates[1].ID},
			ModelParameters:   []map[string]any{},
		}

		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:1], templates[:2], testCases, nil
		})

		// Create the run
		run, err := s.client.CreateRun(ctx, task.ID, req)
		require.NoError(t, err, "could not create run with valid parameters")
		require.NotNil(t, run, "expected run response to be non-nil")
		require.Equal(t, 4, run.NumResults, "expected 4 results in the run")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, run.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, enum.TaskStatusCompleted.String(), run.Status, "expected run status to be completed")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListModelResults(ctx, run.ID, ulid.Null, cursor)
		require.NoError(t, err, "could not list model results for run")
		require.Len(t, page.ModelResults, 4, "expected 4 model results for run")
		for _, result := range page.ModelResults {
			require.Equal(t, enum.TaskStatusFailed.String(), result.Status.String(), "expected model result status to be failed")
			require.Empty(t, result.Output.String, "expected no output for failed model results")
		}
	})

	s.T().Run("Inference500Error", func(t *testing.T) {
		defer s.resetStore()
		defer s.resetTasks()

		// Simulate a 500 error returned by the inference service
		inferenceMock.SetChatCompleteFunc(func(ctx context.Context, model string, messages []map[string]string, options map[string]any) (*ai.ChatResponse, error) {
			return nil, inference.ErrNotAvailable
		})

		// Create a run with valid parameters
		req := &api.CreateRunRequest{
			ModelIDs:          []ulid.ULID{llms[0].ID},
			PromptTemplateIDs: []ulid.ULID{templates[0].ID, templates[1].ID},
			ModelParameters:   []map[string]any{},
		}

		mock.SetGetRunArtifacts(func(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
			return llms[:1], templates[:2], testCases, nil
		})

		// Create the run
		run, err := s.client.CreateRun(ctx, task.ID, req)
		require.NoError(t, err, "could not create run with valid parameters")
		require.NotNil(t, run, "expected run response to be non-nil")
		require.Equal(t, 4, run.NumResults, "expected 4 results in the run")

		// Wait for model results to be available
		s.stopTasks()

		// Retrieve the run from the database
		run, err = s.client.GetRun(ctx, run.ID)
		require.NoError(t, err, "could not get created run")
		require.Equal(t, enum.TaskStatusRunning.String(), run.Status, "expected run status to be running")

		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.MaxPageSize)
		page, err := s.getMockStore().ListModelResults(ctx, run.ID, ulid.Null, cursor)
		require.NoError(t, err, "could not list model results for run")
		require.Len(t, page.ModelResults, 4, "expected 4 model results for run")
		for _, result := range page.ModelResults {
			// TODO: Status does not update after max retries so it will be in the
			// running state for now.
			require.Equal(t, enum.TaskStatusRunning.String(), result.Status.String(), "expected model result status to be running")
			require.Empty(t, result.Output.String, "expected no output for failed model results")
		}
	})
}

func (s *serverTestSuite) TestGetRun() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	run := &models.Run{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
		},
		Status: enum.TaskStatusCompleted,
	}
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
		},
		Name:        "Summary Task",
		Description: "A task for summarization",
		Type:        enum.TaskSummarization,
	}

	run.SetTask(task)
	results := []*models.ModelResult{
		{
			ClassID: ulid.Make(),
			Status:  enum.TaskStatusCompleted,
			Output: sql.NullString{
				String: "This is a completed result",
				Valid:  true,
			},
		},
		{
			ClassID: ulid.Make(),
			Status:  enum.TaskStatusRunning,
		},
	}
	run.SetResults(results)

	mock := s.getMockStore()
	mock.SetRunFixture(run)

	s.T().Run("Success", func(t *testing.T) {
		rep, err := s.client.GetRun(ctx, run.ID)
		require.NoError(t, err, "could not get run")
		require.Equal(t, run.ID, rep.ID, "expected run ID to match fixture")
		require.Equal(t, run.Status.String(), rep.Status, "expected run status to match fixture")
		require.ElementsMatch(t, []ulid.ULID{results[0].ClassID, results[1].ClassID}, rep.ClassIDs, "expected run class IDs to match fixture")
		require.Equal(t, 2, rep.NumResults, "expected 2 results in the run")
		require.Equal(t, 1, rep.NumCompleted, "expected 1 completed result in the run")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		_, err := s.client.GetRun(ctx, ulid.Make())
		require.Error(t, err, "expected error when getting run that does not exist")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteRun() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run fixtures for the database
	run := &models.Run{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
		},
		Status: enum.TaskStatusCompleted,
	}
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
		},
		Name:        "Summary Task",
		Description: "A task for summarization",
		Type:        enum.TaskSummarization,
	}

	run.SetTask(task)

	mock := s.getMockStore()
	mock.SetRunFixture(run)

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		err := s.client.DeleteRun(ctx, run.ID)
		require.NoError(t, err, "could not delete run")

		// Verify the run is deleted
		_, err = s.client.GetRun(ctx, run.ID)
		require.Error(t, err, "expected error when getting deleted run")
		CheckStatusCode(t, err, http.StatusNotFound)
	})

	s.T().Run("NotFound", func(t *testing.T) {
		err := s.client.DeleteRun(ctx, ulid.Make())
		require.Error(t, err, "expected error when deleting run that does not exist")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}
