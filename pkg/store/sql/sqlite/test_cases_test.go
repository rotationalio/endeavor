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

func (s *storeTestSuite) TestListTestCases() {
	s.T().Skip("Skipping test due to models refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// List all test cases for a specific task
		taskID := mustParseHexULID("0196fdc845bafc32e823c58472016a4d")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

		page, err := s.store.ListTestCases(ctx, taskID, cursor)
		require.NoError(err, "failed to list test cases")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.TestCases, 2, "expected 2 test cases, have the fixtures changed?")

		// Pagination cursor should not be set since all results are returned
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.Nil(page.NextPage, "expected no next page cursor")
		for _, testCase := range page.TestCases {
			require.NotEmpty(testCase.ID, "test case ID should not be empty")
			require.NotEmpty(testCase.Inputs, "test case inputs should not be empty")
			require.NotEmpty(testCase.OutputType, "test case output type should not be empty")
			require.NotZero(testCase.Created, "test case created time should not be zero")
			require.NotZero(testCase.Modified, "test case modified time should not be zero")
		}

		// Ensure that inputs are correctly deserialized
		expectedInputs := models.TemplateArgs{
			"input": &models.TypedValue{
				Type:  enum.DataTypeString,
				Value: "Generate an example JSON object",
			},
			"num_keys": &models.TypedValue{
				Type:  enum.DataTypeUInt,
				Value: uint(1),
			},
		}
		require.Equal(expectedInputs, page.TestCases[0].Inputs, "incorrect inputs retrieved for test case")
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// List test cases, one per page
		taskID := mustParseHexULID("0196fdc845bafc32e823c58472016a4d")
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)

		page, err := s.store.ListTestCases(ctx, taskID, cursor)
		require.NoError(err, "failed to list test cases with pagination")
		require.NotNil(page, "returned page should not be nil")
		require.Len(page.TestCases, 1, "expected 1 test case per page")

		// Check the first test case
		testCase := page.TestCases[0]
		require.NotEmpty(testCase.ID, "test case ID should not be empty")
		require.NotEmpty(testCase.Inputs, "test case inputs should not be empty")
		require.NotEmpty(testCase.OutputType, "test case output type should not be empty")
		require.NotZero(testCase.Created, "test case created time should not be zero")
		require.NotZero(testCase.Modified, "test case modified time should not be zero")

		// Check if pagination cursor is set for next page
		require.Nil(page.PrevPage, "expected no previous page cursor")
		require.NotNil(page.NextPage, "expected a next page cursor")

		// Fetch the next page using the cursor
		nextPage, err := s.store.ListTestCases(ctx, taskID, page.NextPage)
		require.NoError(err, "failed to list next page of test cases")
		require.NotNil(nextPage, "returned next page should not be nil")
		require.Len(nextPage.TestCases, 1, "expected 1 test case on next page")
		require.NotNil(nextPage.PrevPage, "expected a previous page cursor")
		require.NotEqual(testCase.ID, nextPage.TestCases[0].ID, "should have retrieved a different page")

		// Fetch the previous page
		prevPage, err := s.store.ListTestCases(ctx, taskID, nextPage.PrevPage)
		require.NoError(err, "failed to list previous page of test cases")
		require.NotNil(prevPage, "returned previous page should not be nil")
		require.Len(prevPage.TestCases, 1, "expected 1 test case on previous page")
		require.Equal(testCase.ID, prevPage.TestCases[0].ID, "previous page should have the same test case as the first page")
		require.Nil(prevPage.PrevPage, "previous page should not have a previous cursor since it's the first page")
		require.NotNil(prevPage.NextPage, "expected a next page cursor for the first page")
	})
}

func (s *storeTestSuite) TestGetTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Get a specific test case by ID
		testCaseID := mustParseHexULID("01971c8b6ab06c9e92a7428f3a20f7ae")
		testCase, err := s.store.GetTestCase(ctx, testCaseID)
		require.NoError(err, "failed to get test case by ID")
		require.NotNil(testCase, "returned test case should not be nil")

		// Validate the retrieved test case
		require.Equal(testCaseID, testCase.ID, "test case ID should match requested ID")
		require.NotEmpty(testCase.Inputs, "test case inputs should not be empty")
		require.NotEmpty(testCase.OutputType, "test case output type should not be empty")
		require.NotZero(testCase.Created, "test case created time should not be zero")
		require.NotZero(testCase.Modified, "test case modified time should not be zero")

		// Ensure inputs are correctly deserialized
		expectedInputs := models.TemplateArgs{
			"text": &models.TypedValue{
				Type:  enum.DataTypeString,
				Value: "This is a document",
			},
		}
		require.Equal(expectedInputs, testCase.Inputs, "incorrect inputs retrieved for test case")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to get a non-existent test case
		_, err := s.store.GetTestCase(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestCreateTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		defer s.ResetDB()

		// Create a new test case
		taskID := mustParseHexULID("0196fdc845bafc32e823c58472016a4d")
		testCase := &models.TestCase{
			TaskID: taskID,
			Inputs: models.TemplateArgs{
				"input": &models.TypedValue{
					Type:  enum.DataTypeString,
					Value: "Generate an example JSON object",
				},
				"num_keys": &models.TypedValue{
					Type:  enum.DataTypeUInt,
					Value: uint(1),
				},
			},
			ExpectedOutput: `{"key1": "value1"}`,
			OutputType:     enum.MimeTypeApplicationJSON,
		}

		err := s.store.CreateTestCase(ctx, testCase)
		require.NoError(err, "failed to create test case")

		// Retrieve the created test case to verify
		retrieved, err := s.store.GetTestCase(ctx, testCase.ID)
		require.NoError(err, "failed to retrieve created test case")
		require.NotNil(retrieved, "retrieved test case should not be nil")
		require.Equal(testCase.ID, retrieved.ID, "test case ID should match")
		require.Equal(testCase.Inputs, retrieved.Inputs, "test case inputs should match")
		require.Equal(testCase.ExpectedOutput, retrieved.ExpectedOutput, "test case output should match")
		require.Equal(testCase.OutputType, retrieved.OutputType, "test case output type should match")
	})

	s.T().Run("NoIDOnCreate", func(t *testing.T) {
		// ID should not be allowed on create
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}

		err := s.store.CreateTestCase(ctx, testCase)
		require.ErrorIs(err, errors.ErrIDOnCreate, "expected ID on create error")
	})
}

func (s *storeTestSuite) TestUpdateTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	require := s.Require()
	ctx := context.Background()

	s.T().Run("Success", func(t *testing.T) {
		// Update an existing test case
		testCaseID := mustParseHexULID("01971c8b6ab05cc2d2e8a3b078ab2d76")
		testCase, err := s.store.GetTestCase(ctx, testCaseID)
		require.NoError(err, "failed to get test case")
		require.NotNil(testCase, "test case should not be nil")

		testCase.Inputs["input"] = &models.TypedValue{
			Type:  enum.DataTypeString,
			Value: "What's your name?",
		}
		testCase.ExpectedOutput = "Comment tappelle-tu?"
		err = s.store.UpdateTestCase(ctx, testCase)
		require.NoError(err, "failed to update test case")

		// Retrieve the updated test case by ID
		retrieved, err := s.store.GetTestCase(ctx, testCaseID)
		require.NoError(err, "failed to get updated test case")
		require.Equal(testCase.ID, retrieved.ID, "test case ID should match")
		require.Equal(testCase.ExpectedOutput, retrieved.ExpectedOutput, "test case output should match after update")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error for a non-existent test case
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
		}
		err := s.store.UpdateTestCase(ctx, testCase)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error")
	})
}

func (s *storeTestSuite) TestDeleteTestCase() {
	require := s.Require()
	ctx := context.Background()

	s.T().Run("DeleteTestCase", func(t *testing.T) {
		defer s.ResetDB()

		// Delete an existing test case
		testCaseID := mustParseHexULID("01971c8b6ab06c9e92a7428f3a20f7ae")
		err := s.store.DeleteTestCase(ctx, testCaseID)
		require.NoError(err, "failed to delete test case")

		// Attempt to retrieve the deleted test case
		_, err = s.store.GetTestCase(ctx, testCaseID)
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error after deletion")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Attempt to delete a non-existent test case
		err := s.store.DeleteTestCase(ctx, ulid.Make())
		require.ErrorIs(err, errors.ErrNotFound, "expected not found error for non-existent test case")
	})
}
