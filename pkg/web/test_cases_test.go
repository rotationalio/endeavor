package web_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
	"golang.org/x/net/context"
)

func (s *serverTestSuite) TestListTestCases() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test case fixtures for the database
	testCases := []*models.TestCase{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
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
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
			},
			Inputs: models.TemplateArgs{
				"input": &models.TypedValue{
					Type:  enum.DataTypeString,
					Value: "Generate an example JSON object",
				},
			},
			ExpectedOutput: "{\"key\": \"value\"}",
			OutputType:     enum.MimeTypeApplicationJSON,
		},
	}
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "Summary Task",
		Description: "A task to summarize text",
	}
	for _, tc := range testCases {
		tc.SetTask(task)
	}

	mock := s.getMockStore()
	for _, tc := range testCases {
		mock.SetTestCaseFixture(tc)
	}

	s.T().Run("NoTestCases", func(t *testing.T) {
		rep, err := s.client.ListTestCases(ctx, ulid.Make(), nil)
		require.NoError(t, err, "could not list test cases")
		require.Empty(t, rep.TestCases, "expected no test cases in the response")
	})

	s.T().Run("BadToken", func(t *testing.T) {
		query := &api.TestCaseListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListTestCases(ctx, ulid.Make(), query)
		require.Error(t, err, "expected error when listing test cases with bad token")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("DefaultCursor", func(t *testing.T) {
		// Make a request to list test cases
		rep, err := s.client.ListTestCases(ctx, task.ID, nil)
		require.NoError(t, err, "could not list test cases")
		require.Len(t, rep.TestCases, 2, "expected two test cases in the response")
		for i, tc := range rep.TestCases {
			require.Equal(t, testCases[i].ID, tc.ID, "expected test case ID to match")
			require.NotEmpty(t, tc.Inputs, "expected test case inputs to be set")
			require.Equal(t, testCases[i].ExpectedOutput, tc.Output, "expected test case output to match")
			require.Equal(t, testCases[i].OutputType.String(), tc.OutputType, "expected test case output type to match")
		}
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token")
	})

	s.T().Run("SinglePageResponse", func(t *testing.T) {
		query := &api.TestCaseListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListTestCases(ctx, task.ID, query)
		require.NoError(t, err, "could not list test cases")

		require.Len(t, rep.TestCases, 2, "expected two test cases in the response")
		require.Empty(t, rep.Page.NextPageToken, "expected no next page token")
		require.Empty(t, rep.Page.PrevPageToken, "expected no previous page token")
	})

	s.T().Run("MultiplePagesResponse", func(t *testing.T) {
		query := &api.TestCaseListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListTestCases(ctx, task.ID, query)
		require.NoError(t, err, "could not list test cases")

		require.Len(t, rep.TestCases, 1, "expected one test case in the response")
		require.NotEmpty(t, rep.Page, "expected next page token to be set")

		// Fetch the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListTestCases(ctx, task.ID, query)
		require.NoError(t, err, "could not list test cases on second page")
		require.Len(t, rep2.TestCases, 1, "expected one test case on second page")
		require.Equal(t, testCases[1].ID, rep2.TestCases[0].ID, "second page should have the second test case")
		require.Empty(t, rep2.Page.NextPageToken, "expected no next page token on last page")
		require.NotEmpty(t, rep2.Page.PrevPageToken, "expected previous page token to be set")

		// Fetch the previous page
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListTestCases(ctx, task.ID, query)
		require.NoError(t, err, "could not list test cases on previous page")
		require.Len(t, rep3.TestCases, 1, "expected one test case on previous page")
		require.Equal(t, testCases[0].ID, rep3.TestCases[0].ID, "previous page should have the first test case")
		require.NotEmpty(t, rep3.Page.NextPageToken, "expected next page token on first page")
		require.Empty(t, rep3.Page.PrevPageToken, "expected no previous page token on first page")
	})
}

func (s *serverTestSuite) TestCreateTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()
		request := &api.TestCase{
			Inputs:     map[string]*api.TypedValue{"input1": {Type: enum.DataTypeString, Value: "value1"}, "input2": {Type: enum.DataTypeString, Value: "value2"}},
			Output:     "expected output",
			OutputType: enum.OutputTypeText.String(),
		}

		rep, err := s.client.CreateTestCase(ctx, ulid.Make(), request)
		require.NoError(t, err, "could not create test case")
		require.NotNil(t, rep, "expected a valid test case response")
		require.NotEmpty(t, rep.ID, "expected test case ID to be set")
		require.Equal(t, request.Inputs, rep.Inputs, "expected test case inputs to match")
		require.Equal(t, request.Output, rep.Output, "expected test case output to match")
		require.Equal(t, request.OutputType, rep.OutputType, "expected test case output type to match")

		// Test case should be created in the store
		tc, err := s.getMockStore().GetTestCase(ctx, rep.ID)
		require.NoError(t, err, "could not retrieve created test case from store")
		require.Equal(t, rep.ID, tc.ID, "retrieved test case ID should match created test case ID")
		require.Equal(t, request.Inputs["input1"].Value, tc.Inputs["input1"].Value, "retrieved test case input1 should match created test case input1")
		require.Equal(t, request.Inputs["input2"].Value, tc.Inputs["input2"].Value, "retrieved test case input2 should match created test case input2")
		require.Equal(t, request.Output, tc.ExpectedOutput, "retrieved test case output should match created test case output")
		require.Equal(t, enum.OutputTypeText, tc.OutputType, "retrieved test case output type should match created test case output type")
	})

	s.T().Run("MissingOutput", func(t *testing.T) {
		defer s.resetStore()
		request := &api.TestCase{
			Inputs:     map[string]*api.TypedValue{"input1": {Type: enum.DataTypeString, Value: "value1"}, "input2": {Type: enum.DataTypeString, Value: "value2"}},
			OutputType: enum.OutputTypeText.String(),
		}

		_, err := s.client.CreateTestCase(ctx, ulid.Make(), request)
		require.Error(t, err, "expected error when creating test case without output")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("MissingOutputType", func(t *testing.T) {
		defer s.resetStore()
		request := &api.TestCase{
			Inputs: map[string]*api.TypedValue{
				"input1": {Type: enum.DataTypeString, Value: "value1"},
				"input2": {Type: enum.DataTypeString, Value: "value2"},
			},
			Output: "expected output",
		}

		_, err := s.client.CreateTestCase(ctx, ulid.Make(), request)
		require.Error(t, err, "expected error when creating test case without output type")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})
}

func (s *serverTestSuite) TestGetTestCase() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		// Set up a test case fixture in the mock store
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Inputs: map[string]*models.TypedValue{
				"input1": {Type: enum.DataTypeString, Value: "value1"},
				"input2": {Type: enum.DataTypeString, Value: "value2"},
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}
		mock.SetTestCaseFixture(testCase)

		testCaseID := ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0")
		rep, err := s.client.GetTestCase(ctx, testCaseID)
		require.NoError(t, err, "could not get test case")
		require.NotNil(t, rep, "expected a valid test case response")
		require.Equal(t, testCaseID, rep.ID, "expected test case ID to match")
		require.Equal(t, testCase.Inputs["input1"].Value, rep.Inputs["input1"].Value, "expected test case input1 to match")
		require.Equal(t, testCase.Inputs["input2"].Value, rep.Inputs["input2"].Value, "expected test case input2 to match")
		require.Equal(t, testCase.ExpectedOutput, rep.Output, "expected test case output to match")
		require.Equal(t, testCase.OutputType.String(), rep.OutputType, "expected test case output type to match")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		testCaseID := ulid.Make()
		_, err := s.client.GetTestCase(ctx, testCaseID)
		require.Error(t, err, "expected error when getting non-existent test case")
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.TestCase{
		Inputs:     map[string]*api.TypedValue{"input1": {Type: enum.DataTypeString, Value: "updated value1"}, "input2": {Type: enum.DataTypeString, Value: "updated value2"}},
		Output:     "updated output",
		OutputType: enum.OutputTypeText.String(),
	}

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		// Set up a test case fixture in the mock store
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Inputs: map[string]*models.TypedValue{
				"input1": {Type: enum.DataTypeString, Value: "value1"},
				"input2": {Type: enum.DataTypeString, Value: "value2"},
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}
		mock := s.getMockStore()
		mock.SetTestCaseFixture(testCase)

		update.ID = testCase.ID
		rep, err := s.client.UpdateTestCase(ctx, update)
		require.NoError(t, err, "could not update test case")
		require.NotNil(t, rep, "expected a valid test case response")
		require.Equal(t, testCase.ID, rep.ID, "expected test case ID to match")
		require.Equal(t, update.Inputs, rep.Inputs, "expected updated inputs to match")
		require.Equal(t, update.Output, rep.Output, "expected updated output to match")
		require.Equal(t, update.OutputType, rep.OutputType, "expected updated output type to match")

		// Verify the test case was updated in the store
		tc, err := s.getMockStore().GetTestCase(ctx, testCase.ID)
		require.NoError(t, err, "could not retrieve updated test case from store")
		require.Equal(t, testCase.ID, tc.ID, "retrieved test case ID should match updated test case ID")
		require.Equal(t, update.Inputs["input1"].Value, tc.Inputs["input1"].Value, "retrieved test case input1 should match updated input1")
		require.Equal(t, update.Inputs["input2"].Value, tc.Inputs["input2"].Value, "retrieved test case input2 should match updated input2")
		require.Equal(t, update.Output, tc.ExpectedOutput, "retrieved test case output should match updated output")
		require.Equal(t, enum.OutputTypeText, tc.OutputType, "retrieved test case output type should match updated output type")
	})

	s.T().Run("MissingOutput", func(t *testing.T) {
		defer s.resetStore()
		_, err := s.client.UpdateTestCase(ctx, &api.TestCase{
			ID:         ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			Inputs:     map[string]*api.TypedValue{"input1": {Type: enum.DataTypeString, Value: "value1"}, "input2": {Type: enum.DataTypeString, Value: "value2"}},
			OutputType: enum.OutputTypeText.String(),
		})
		require.Error(t, err, "expected error when updating test case without output")
		CheckStatusCode(t, err, http.StatusUnprocessableEntity)
	})

	s.T().Run("NotFound", func(t *testing.T) {
		update.ID = ulid.Make()
		_, err := s.client.UpdateTestCase(ctx, update)
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteTestCase() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.T().Run("Success", func(t *testing.T) {
		defer s.resetStore()

		// Set up a test case fixture in the mock store
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			Inputs: map[string]*models.TypedValue{
				"input1": {Type: enum.DataTypeString, Value: "value1"},
				"input2": {Type: enum.DataTypeString, Value: "value2"},
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}
		mock := s.getMockStore()
		mock.SetTestCaseFixture(testCase)

		err := s.client.DeleteTestCase(ctx, testCase.ID)
		require.NoError(t, err, "could not delete test case")

		// Verify the test case was deleted from the store
		_, err = s.getMockStore().GetTestCase(ctx, testCase.ID)
		require.Error(t, err, "expected error when retrieving deleted test case")
	})

	s.T().Run("NotFound", func(t *testing.T) {
		err := s.client.DeleteTestCase(ctx, ulid.Make())
		CheckStatusCode(t, err, http.StatusNotFound)
	})
}
