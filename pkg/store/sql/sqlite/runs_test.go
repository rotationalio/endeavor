package sqlite_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListRuns() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List all runs with default cursor
		taskID := mustParseHexULID("0196fdc845ba75f266e3911ca4df4af6")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

		page, err := s.store.ListRuns(ctx, taskID, cursor)
		require.NoError(err, "should list runs without error")
		require.NotNil(page, "should return a run page")
		require.Len(page.Runs, 2, "expected 2 runs in the task, have the fixtures changed?")

		// Pagination cursor should not be set since all results are returned
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.Nil(page.NextPage, "expected no next page cursor")
		for _, run := range page.Runs {
			require.Equal(taskID, run.TaskID, "run should belong to the task")
			require.NotEmpty(run.ID, "run ID should not be empty")
			require.NotEmpty(run.Status, "run status should not be empty")
			require.NotZero(run.Created, "run created timestamp should not be zero")
			require.NotZero(run.Modified, "run modified timestamp should not be zero")
		}
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List runs, one run per page
		taskID := mustParseHexULID("0196fdc845ba75f266e3911ca4df4af6")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)

		page, err := s.store.ListRuns(ctx, taskID, cursor)
		require.NoError(err, "should list runs without error")
		require.NotNil(page, "should return a run page")
		require.Len(page.Runs, 1, "expected 1 run in the first page")

		// Ensure the first run is returned
		firstResult := page.Runs[0]
		require.NotEmpty(firstResult.ID, "run ID should not be empty")
		require.Equal(taskID, firstResult.TaskID, "run should belong to the task")
		require.NotEmpty(firstResult.Status, "run status should not be empty")

		// Pagination cursor should be set for the next page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.NotNil(page.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListRuns(ctx, taskID, page.NextPage)
		require.NoError(err, "should list runs without error for the next page")
		require.NotNil(nextPage, "should return a run page for the next page")
		require.Len(nextPage.Runs, 1, "expected 1 run in the next page")
		require.NotEqual(page.Runs[0].ID, nextPage.Runs[0].ID, "next page should return a different run")

		// Fetch the previous page
		prevPage, err := s.store.ListRuns(ctx, taskID, nextPage.PrevPage)
		require.NoError(err, "should list runs without error for the previous page")
		require.NotNil(prevPage, "should return a run page for the previous page")
		require.Len(prevPage.Runs, 1, "expected 1 run in the previous page")
		require.Equal(firstResult.ID, prevPage.Runs[0].ID, "previous page should return the same run as the first page")
		require.Nil(prevPage.PrevPage, "previous page should not have a cursor since it's the first page")
		require.NotNil(prevPage.NextPage, "previous page should have a next page cursor")
	})
}

func (s *storeTestSuite) TestListActiveRuns() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		runs, err := s.store.ListActiveRuns(ctx)
		require.NoError(err, "should list active runs without error")
		require.Len(runs, 1, "expected 1 active run, have the fixtures changed?")

		for _, run := range runs {
			require.NotEmpty(run.ID, "run ID should not be empty")
			require.NotEmpty(run.Status, "run status should not be empty")
			require.NotZero(run.Created, "run created timestamp should not be zero")
			require.NotZero(run.Modified, "run modified timestamp should not be zero")
			require.Equal(enum.TaskStatusRunning, run.Status, "run status should be 'running'")
		}
	})
}

func (s *storeTestSuite) TestGetRun() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Get a specific run by ID
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		run, err := s.store.GetRun(ctx, runID)
		require.NoError(err, "should get run without error")
		require.NotNil(run, "should return a run")
		require.Equal(runID, run.ID, "run ID should match the requested ID")
		require.NotEmpty(run.Status, "run status should not be empty")
		require.NotZero(run.Created, "run created timestamp should not be zero")
		require.NotZero(run.Modified, "run modified timestamp should not be zero")

		// Ensure model result data is populated
		numIDs, err := run.ClassIDs()
		require.NoError(err, "class IDs are not on the retrieved run")
		require.Len(numIDs, 2, "should have 2 class IDs associated with the run")
		results, err := run.Results()
		require.NoError(err, "model results are not on the retrieved run")
		require.Len(results, 2, "should have 2 model results associated with the run")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to get a non-existent run
		run, err := s.store.GetRun(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "should return an error for non-existent run")
		require.Nil(run, "should not return a run for non-existent ID")
	})
}

func (s *storeTestSuite) TestGetRunArtifacts() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Get artifacts for a specific task
		taskID := mustParseHexULID("0196fdc845ba75f266e3911ca4df4af6")
		modelIDs := []ulid.ULID{
			mustParseHexULID("01972313ec9ed6314092481f2ecab12e"),
			mustParseHexULID("01972313ec9e9c04effcfae17cc01427"),
		}
		promptTemplateIDs := []ulid.ULID{
			mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f"),
		}

		llms, templates, cases, err := s.store.GetRunArtifacts(ctx, taskID, modelIDs, promptTemplateIDs)
		require.NoError(err, "should get run artifacts without error")
		require.NotNil(llms, "should return LLM artifacts")
		require.NotNil(templates, "should return prompt template artifacts")
		require.NotNil(cases, "should return test case artifacts")

		// Verify the returned artifacts
		require.Len(llms, 2, "should return 2 LLMs for the task")
		require.Len(templates, 1, "should return 1 prompt template for the task")
		require.Len(cases, 1, "should return 1 test case for the task")

		for _, llm := range llms {
			require.NotEmpty(llm.Provider, "LLM provider should not be empty")
			require.NotEmpty(llm.Name, "LLM name should not be empty")
		}

		// Should be able to render the prompt template with the test case
		expectedTemplate := models.MessagePrompt{
			{
				Role:    enum.RoleTypeSystem,
				Content: "You are a helpful assistant",
			},
			{
				Role:    enum.RoleTypeUser,
				Content: "Write a summary of the following text: This is a document",
			},
		}
		rendered, err := templates[0].Render(cases[0].Inputs)
		require.NoError(err, "should render prompt template without error")
		require.Equal(expectedTemplate, rendered, "rendered prompt template should match expected output")
	})

	s.T().Run("MissingModels", func(t *testing.T) {
		// Should return missing results if models are not found
		modelIDs := []ulid.ULID{
			ulid.Make(),
		}
		_, _, _, err := s.store.GetRunArtifacts(ctx, ulid.Make(), modelIDs, nil)
		require.ErrorIs(err, errors.ErrMissingResults, "should return not found error for non-existent model")
	})

	s.T().Run("MissingTemplates", func(t *testing.T) {
		// Should return missing results if prompt templates are not found
		promptTemplateIDs := []ulid.ULID{
			ulid.Make(),
		}
		_, _, _, err := s.store.GetRunArtifacts(ctx, ulid.Make(), nil, promptTemplateIDs)
		require.ErrorIs(err, errors.ErrMissingResults, "should return not found error for non-existent prompt template")
	})
}

func (s *storeTestSuite) TestCreateRun() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new run
		taskID := mustParseHexULID("0196fdc845ba75f266e3911ca4df4af6")
		run := &models.Run{
			TaskID: taskID,
			Status: enum.TaskStatusCreated,
		}
		run.SetResults([]*models.ModelResult{
			{
				ModelID:          mustParseHexULID("01972313ec9ed6314092481f2ecab12e"),
				TestCaseID:       mustParseHexULID("01971c8b6ab06c9e92a7428f3a20f7ae"),
				PromptTemplateID: mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f"),
				ClassID:          mustParseHexULID("01972313ec9e033549782f3a772765d9"),
				AsyncTaskID:      "async-task-123",
				Status:           enum.TaskStatusCreated,
				ModelParams: models.ModelParameters{
					"temperature": 0.7,
				},
			},
			{
				ModelID:          mustParseHexULID("01972313ec9e9c04effcfae17cc01427"),
				TestCaseID:       mustParseHexULID("01971c8b6ab06c9e92a7428f3a20f7ae"),
				PromptTemplateID: mustParseHexULID("0196fdc845ba12253b62e62e498ccb1f"),
				ClassID:          mustParseHexULID("01972313ec9e033549782f3a772765d9"),
				AsyncTaskID:      "async-task-456",
				Status:           enum.TaskStatusCreated,
				ModelParams: models.ModelParameters{
					"temperature": 0.7,
				},
			},
		})

		err := s.store.CreateRun(ctx, run)
		require.NoError(err, "should create run without error")

		// Verify the run was created
		fetchedRun, err := s.store.GetRun(ctx, run.ID)
		require.NoError(err, "should fetch created run without error")
		require.NotNil(fetchedRun, "should return the created run")
		require.Equal(run.ID, fetchedRun.ID, "fetched run ID should match created run ID")
		require.Equal(taskID, fetchedRun.TaskID, "fetched run should belong to the correct task")
		require.Equal(enum.TaskStatusCreated, fetchedRun.Status, "fetched run status should match created status")

		// There should be two model results associated with the run
		page, err := s.store.ListModelResults(ctx, run.ID, ulid.Null, models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize))
		require.NoError(err, "should list model results without error")
		require.NotNil(page, "should return a model result page")
		require.Len(page.ModelResults, 2, "should have 2 model results associated with the run")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		run := &models.Run{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateRun(ctx, run)
		require.ErrorIs(err, errors.ErrIDOnCreate, "should return error for ID on create")
	})
}

func (s *storeTestSuite) TestUpdateRun() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Update an existing run
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		run, err := s.store.GetRun(ctx, runID)
		require.NoError(err, "should get run without error")
		require.NotNil(run, "should return a run")

		// Update the status and modified timestamp
		run.Status = enum.TaskStatusFailed

		// Update the status of a single result
		results, err := run.Results()
		require.NoError(err, "no results returned with the run model")
		require.Len(results, 2, "should have 2 model results associated with the run")
		results[0].Status = enum.TaskStatusFailed

		err = s.store.UpdateRun(ctx, run)
		require.NoError(err, "should update run without error")

		// Verify the run was updated
		fetchedRun, err := s.store.GetRun(ctx, runID)
		require.NoError(err, "should fetch updated run without error")
		require.NotNil(fetchedRun, "should return the updated run")
		require.Equal(runID, fetchedRun.ID, "fetched run ID should match updated run ID")
		require.Equal(enum.TaskStatusFailed, fetchedRun.Status, "fetched run status should match updated status")
		require.NotZero(fetchedRun.Modified, "run modified timestamp should be updated")

		// Verify the model result status was updated
		results, err = fetchedRun.Results()
		require.NoError(err, "should fetch model results without error")
		require.Equal(enum.TaskStatusFailed, results[0].Status, "expected model result status to be updated")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to update a non-existent run
		run := &models.Run{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}
		run.SetResults([]*models.ModelResult{})

		err := s.store.UpdateRun(ctx, run)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestDeleteRun() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Delete an existing run
		runID := mustParseHexULID("01972313ec9e3e90cf6f11be67f65b00")
		err := s.store.DeleteRun(ctx, runID)
		require.NoError(err, "should delete run without error")

		// Verify the run was deleted
		run, err := s.store.GetRun(ctx, runID)
		require.ErrorIs(err, errors.ErrNotFound, "should return not found error for deleted run")
		require.Nil(run, "should not return a run for deleted ID")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to delete a non-existent run
		err := s.store.DeleteRun(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for non-existent run")
	})
}
