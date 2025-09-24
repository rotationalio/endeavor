package server_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/prompts"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"golang.org/x/net/context"
)

func (s *serverTestSuite) TestListTestCases() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test case fixtures for the database
	testCases := []*models.TestCase{
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			InputContext: prompts.Context{
				"input":    "Generate an example JSON object",
				"num_keys": uint(1),
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBXV5WGMPM1HSP1RRVB0H"),
			},
			InputContext: prompts.Context{
				"input": "Generate an example JSON object",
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

	s.Run("NoTestCases", func() {
		rep, err := s.client.ListTestCases(ctx, ulid.Make(), nil)
		s.NoError(err, "could not list test cases")
		s.Empty(rep.TestCases, "expected no test cases in the response")
	})

	s.Run("BadToken", func() {
		query := &api.TestCaseListQuery{
			PageQuery: api.PageQuery{
				NextPageToken: "this is not a page token",
			},
		}
		_, err := s.client.ListTestCases(ctx, ulid.Make(), query)
		s.Error(err, "expected error when listing test cases with bad token")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("DefaultCursor", func() {
		// Make a request to list test cases
		rep, err := s.client.ListTestCases(ctx, task.ID, nil)
		s.NoError(err, "could not list test cases")
		s.Len(rep.TestCases, 2, "expected two test cases in the response")
		for i, tc := range rep.TestCases {
			s.Equal(testCases[i].ID, tc.ID, "expected test case ID to match")
			s.NotEmpty(tc.InputContext, "expected test case inputs to be set")
			s.Equal(testCases[i].ExpectedOutput, tc.ExpectedOutput, "expected test case output to match")
			s.Equal(testCases[i].OutputType.String(), tc.OutputType, "expected test case output type to match")
		}
		s.Empty(rep.Page.NextPageToken, "expected no next page token")
		s.Empty(rep.Page.PrevPageToken, "expected no previous page token")
	})

	s.Run("SinglePageResponse", func() {
		query := &api.TestCaseListQuery{
			PageQuery: api.PageQuery{
				PageSize: 2,
			},
		}
		rep, err := s.client.ListTestCases(ctx, task.ID, query)
		s.NoError(err, "could not list test cases")

		s.Len(rep.TestCases, 2, "expected two test cases in the response")
		s.Empty(rep.Page.NextPageToken, "expected no next page token")
		s.Empty(rep.Page.PrevPageToken, "expected no previous page token")
	})

	s.Run("MultiplePagesResponse", func() {
		query := &api.TestCaseListQuery{
			PageQuery: api.PageQuery{
				PageSize: 1,
			},
		}
		rep, err := s.client.ListTestCases(ctx, task.ID, query)
		s.NoError(err, "could not list test cases")

		s.Len(rep.TestCases, 1, "expected one test case in the response")
		s.NotEmpty(rep.Page, "expected next page token to be set")

		// Fetch the next page
		query.NextPageToken = rep.Page.NextPageToken
		rep2, err := s.client.ListTestCases(ctx, task.ID, query)
		s.NoError(err, "could not list test cases on second page")
		s.Len(rep2.TestCases, 1, "expected one test case on second page")
		s.Equal(testCases[1].ID, rep2.TestCases[0].ID, "second page should have the second test case")
		s.Empty(rep2.Page.NextPageToken, "expected no next page token on last page")
		s.NotEmpty(rep2.Page.PrevPageToken, "expected previous page token to be set")

		// Fetch the previous page
		query.NextPageToken = rep2.Page.PrevPageToken
		rep3, err := s.client.ListTestCases(ctx, task.ID, query)
		s.NoError(err, "could not list test cases on previous page")
		s.Len(rep3.TestCases, 1, "expected one test case on previous page")
		s.Equal(testCases[0].ID, rep3.TestCases[0].ID, "previous page should have the first test case")
		s.NotEmpty(rep3.Page.NextPageToken, "expected next page token on first page")
		s.Empty(rep3.Page.PrevPageToken, "expected no previous page token on first page")
	})
}

func (s *serverTestSuite) TestCreateTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("Success", func() {
		defer s.resetStore()
		request := &api.TestCase{
			InputContext:   []byte("{\"input1\": \"value1\", \"input2\": \"value2\"}"),
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}

		rep, err := s.client.CreateTestCase(ctx, ulid.Make(), request)
		s.NoError(err, "could not create test case")
		s.NotNil(rep, "expected a valid test case response")
		s.NotEmpty(rep.ID, "expected test case ID to be set")
		s.Equal(request.InputContext, rep.InputContext, "expected test case inputs to match")
		s.Equal(request.ExpectedOutput, rep.ExpectedOutput, "expected test case output to match")
		s.Equal(request.OutputType, rep.OutputType, "expected test case output type to match")

		// Test case should be created in the store
		tc, err := s.getMockStore().GetTestCase(ctx, rep.ID)
		s.NoError(err, "could not retrieve created test case from store")
		s.Equal(rep.ID, tc.ID, "retrieved test case ID should match created test case ID")

		// Check the inputs and output
		ic, err := tc.InputContext.JSONString()
		s.NoError(err, "could not convert test case inputs to string")
		s.Equal(request.InputContext, ic, "retrieved test case inputs should match created test case inputs")
		s.Equal(request.ExpectedOutput, tc.ExpectedOutput, "retrieved test case output should match created test case output")
		s.Equal(enum.OutputTypeText, tc.OutputType, "retrieved test case output type should match created test case output type")
	})

	s.Run("MissingOutput", func() {
		defer s.resetStore()
		request := &api.TestCase{
			InputContext: []byte("{\"input1\": \"value1\", \"input2\": \"value2\"}"),
			OutputType:   enum.MimeTypeTextPlain,
		}

		_, err := s.client.CreateTestCase(ctx, ulid.Make(), request)
		s.Require().Error(err, "expected error when creating test case without output")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("MissingOutputType", func() {
		defer s.resetStore()
		request := &api.TestCase{
			InputContext:   []byte("{\"input1\": \"value1\", \"input2\": \"value2\"}"),
			ExpectedOutput: "expected output",
		}

		_, err := s.client.CreateTestCase(ctx, ulid.Make(), request)
		s.Require().Error(err, "expected error when creating test case without output type")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})
}

func (s *serverTestSuite) TestGetTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mock := s.getMockStore()

	s.Run("Success", func() {
		defer s.resetStore()

		// Set up a test case fixture in the mock store
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			InputContext: prompts.Context{
				"input1": "value1",
				"input2": "value2",
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}
		mock.SetTestCaseFixture(testCase)

		testCaseID := ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0")
		rep, err := s.client.GetTestCase(ctx, testCaseID)
		s.NoError(err, "could not get test case")
		s.Require().NotNil(rep, "expected a valid test case response")
		s.Require().Equal(testCaseID, rep.ID, "expected test case ID to match")

		// Check the inputs and output
		ic, err := testCase.InputContext.JSONString()
		s.NoError(err, "could not convert test case inputs to string")
		s.Equal(ic, rep.InputContext, "expected test case inputs to match")
		s.Equal(testCase.ExpectedOutput, rep.ExpectedOutput, "expected test case output to match")
		s.Equal(testCase.OutputType.String(), rep.OutputType, "expected test case output type to match")
	})

	s.Run("NotFound", func() {
		testCaseID := ulid.Make()
		_, err := s.client.GetTestCase(ctx, testCaseID)
		s.Require().Error(err, "expected error when getting non-existent test case")
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestUpdateTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := &api.TestCase{
		InputContext:   []byte("{\"input1\": \"updated value1\", \"input2\": \"updated value2\"}"),
		ExpectedOutput: "updated output",
		OutputType:     enum.MimeTypeTextPlain,
	}

	s.Run("Success", func() {
		defer s.resetStore()

		// Set up a test case fixture in the mock store
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			InputContext: prompts.Context{
				"input1": "value1",
				"input2": "value2",
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}
		mock := s.getMockStore()
		mock.SetTestCaseFixture(testCase)

		update.ID = testCase.ID
		rep, err := s.client.UpdateTestCase(ctx, update)
		s.NoError(err, "could not update test case")
		s.Require().NotNil(rep, "expected a valid test case response")
		s.Require().Equal(testCase.ID, rep.ID, "expected test case ID to match")
		s.Require().Equal(update.InputContext, rep.InputContext, "expected updated inputs to match")
		s.Require().Equal(update.ExpectedOutput, rep.ExpectedOutput, "expected updated output to match")
		s.Require().Equal(update.OutputType, rep.OutputType, "expected updated output type to match")

		// Verify the test case was updated in the store
		tc, err := s.getMockStore().GetTestCase(ctx, testCase.ID)
		s.Require().NoError(err, "could not retrieve updated test case from store")
		s.Require().Equal(testCase.ID, tc.ID, "retrieved test case ID should match updated test case ID")

		// Check the inputs and output
		ic, err := tc.InputContext.JSONString()
		s.NoError(err, "could not convert test case inputs to string")
		s.Equal(ic, update.InputContext, "retrieved test case inputs should match updated inputs")
		s.Equal(update.ExpectedOutput, tc.ExpectedOutput, "retrieved test case output should match updated output")
		s.Equal(enum.OutputTypeText, tc.OutputType, "retrieved test case output type should match updated output type")
	})

	s.Run("MissingOutput", func() {
		defer s.resetStore()
		_, err := s.client.UpdateTestCase(ctx, &api.TestCase{
			ID:           ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			InputContext: []byte("{\"input1\": \"value1\", \"input2\": \"value2\"}"),
			OutputType:   enum.MimeTypeApplicationJSON,
		})
		s.Require().Error(err, "expected error when updating test case without output")
		s.CheckStatusCode(err, http.StatusUnprocessableEntity)
	})

	s.Run("NotFound", func() {
		update.ID = ulid.Make()
		_, err := s.client.UpdateTestCase(ctx, update)
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDeleteTestCase() {
	s.T().Skip("Skipping test due to models refactor")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.Run("Success", func() {
		defer s.resetStore()

		// Set up a test case fixture in the mock store
		testCase := &models.TestCase{
			BaseModel: models.BaseModel{
				ID: ulid.MustParse("01JWCDBF6SNW0JNP31BKGEK2B0"),
			},
			InputContext: prompts.Context{
				"input1": "value1",
				"input2": "value2",
			},
			ExpectedOutput: "expected output",
			OutputType:     enum.MimeTypeTextPlain,
		}
		mock := s.getMockStore()
		mock.SetTestCaseFixture(testCase)

		err := s.client.DeleteTestCase(ctx, testCase.ID)
		s.Require().NoError(err, "could not delete test case")

		// Verify the test case was deleted from the store
		_, err = s.getMockStore().GetTestCase(ctx, testCase.ID)
		s.Require().Error(err, "expected error when retrieving deleted test case")
	})

	s.Run("NotFound", func() {
		err := s.client.DeleteTestCase(ctx, ulid.Make())
		s.CheckStatusCode(err, http.StatusNotFound)
	})
}

func (s *serverTestSuite) TestDownloadTestCases() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Set up test case fixtures in the mock store
	testCases := []*models.TestCase{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			InputContext: prompts.Context{
				"question": "What is the capital of France?",
			},
			ExpectedOutput: "Paris",
			OutputType:     enum.MimeTypeTextPlain,
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			InputContext: prompts.Context{
				"question": "Write a JSON object with a weather forecast.",
			},
			ExpectedOutput: "{\"forecast\": \"sunny\"}",
			OutputType:     enum.MimeTypeApplicationJSON,
		},
	}
	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "General Knowledge Task",
		Description: "A task to answer general knowledge questions",
	}
	for _, tc := range testCases {
		tc.SetTask(task)
	}

	mock := s.getMockStore()
	mock.SetTaskFixture(task)
	for _, tc := range testCases {
		mock.SetTestCaseFixture(tc)
	}
	defer s.resetStore()

	s.Run("DownloadJSON", func() {
		path := s.T().TempDir() + "/test_cases.json"
		err := s.client.DownloadTestCases(ctx, task.ID, "json", path)
		s.NoError(err, "could not download test cases")

		// Verify file contents
		data, err := os.ReadFile(path)
		s.NoError(err, "could not read downloaded JSON file")

		var downloaded []*api.TestCase
		err = json.Unmarshal(data, &downloaded)
		s.NoError(err, "could not unmarshal downloaded JSON data")
		s.Len(downloaded, 2, "expected two test cases in downloaded JSON")
		for i, tc := range downloaded {
			s.Equal(testCases[i].ID, tc.ID, "expected test case ID to match")
			ic, err := testCases[i].InputContext.JSONString()
			s.NoError(err, "could not convert test case inputs to string")
			sc, err := json.MarshalIndent(tc.InputContext, "", "  ")
			s.NoError(err, "could not marshal downloaded test case inputs")
			s.Equal(ic, string(sc), "expected test case inputs to match")
			s.Equal(testCases[i].InputType.String(), tc.InputType.String(), "expected test case input type to match")
			s.Equal(testCases[i].ExpectedOutput, tc.ExpectedOutput, "expected test case output to match")
			s.Equal(testCases[i].OutputType.String(), tc.OutputType.String(), "expected test case output type to match")
		}
	})

	s.Run("DownloadCSV", func() {
		path := s.T().TempDir() + "/test_cases.csv"
		err := s.client.DownloadTestCases(ctx, task.ID, "csv", path)
		s.NoError(err, "could not download test cases")

		// Verify file contents
		data, err := os.ReadFile(path)
		s.NoError(err, "could not read downloaded CSV file")

		// Parse CSV content
		reader := csv.NewReader(bytes.NewReader(data))
		records, err := reader.ReadAll()
		s.NoError(err, "could not parse CSV data")
		s.Len(records, 3, "expected three rows in CSV (header + 2 test cases)")

		// Check CSV header
		header := records[0]
		s.Equal([]string{"Name", "Input Context", "Input Type", "Expected Output", "Output Type"}, header, "CSV header should match")

		// Check each test case is represented in the CSV
		for i, tc := range records[1:] {
			s.Equal(testCases[i].Name, tc[0], "expected test case name to match")
			ic, err := testCases[i].InputContext.JSONString()
			s.NoError(err, "could not convert test case inputs to string")
			s.Equal(ic, tc[1], "expected test case inputs to match")
			s.Equal(testCases[i].InputType.String(), tc[2], "expected test case input type to match")
			s.Equal(testCases[i].ExpectedOutput, tc[3], "expected test case output to match")
			s.Equal(testCases[i].OutputType.String(), tc[4], "expected test case output type to match")
		}
	})

	s.Run("UnsupportedFormat", func() {
		path := s.T().TempDir() + "/test_cases.txt"
		err := s.client.DownloadTestCases(ctx, task.ID, "txt", path)
		s.Require().Error(err, "expected error when downloading test cases with unsupported format")
		s.CheckStatusCode(err, http.StatusBadRequest)
	})
}

func (s *serverTestSuite) TestUploadTestCases() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	task := &models.Task{
		BaseModel: models.BaseModel{
			ID: ulid.Make(),
		},
		Name:        "General Knowledge Task",
		Description: "A task to answer general knowledge questions",
	}

	mock := s.getMockStore()
	mock.SetTaskFixture(task)
	defer s.resetStore()

	s.Run("UploadJSON", func() {
		path := "testdata/test_cases.json"
		rep, err := s.client.UploadTestCases(ctx, task.ID, path)
		s.NoError(err, "could not upload test cases")
		s.Len(rep, 3, "expected three test cases to be uploaded, have the fixtures changed?")

		// Verify that the test cases were created in the store
		for _, tc := range rep {
			s.NotEmpty(tc.ID, "expected uploaded test case to have an ID")
			_, err := mock.GetTestCase(ctx, tc.ID)
			s.NoError(err, "could not retrieve uploaded test case from store")
		}
	})

	s.Run("UploadCSV", func() {
		path := "testdata/test_cases.csv"
		rep, err := s.client.UploadTestCases(ctx, task.ID, path)
		s.NoError(err, "could not upload test cases")
		s.Len(rep, 3, "expected three test cases to be uploaded, have the fixtures changed?")

		// Verify that the test cases were created in the store
		for _, tc := range rep {
			s.NotEmpty(tc.ID, "expected uploaded test case to have an ID")
			_, err := mock.GetTestCase(ctx, tc.ID)
			s.NoError(err, "could not retrieve uploaded test case from store")
		}
	})
}
