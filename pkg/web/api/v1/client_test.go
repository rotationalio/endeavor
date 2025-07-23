package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"github.com/rotationalio/endeavor/pkg/web/api/v1"
)

var (
	ctx = context.Background()
)

func TestStatus(t *testing.T) {
	t.Run("Available", func(t *testing.T) {
		fixture := &api.StatusReply{}
		err := loadFixture("testdata/status.json", fixture)
		require.NoError(t, err, "could not load status fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/status",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.Status(ctx)
		require.NoError(t, err, "could not execute status request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Maintenance", func(t *testing.T) {
		fixture := &api.StatusReply{}
		err := loadFixture("testdata/status.json", fixture)
		require.NoError(t, err, "could not load status fixture")
		fixture.Status = "maintenance"

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/status",
			fixture:        fixture,
			statusCode:     http.StatusServiceUnavailable,
		})

		rep, err := client.Status(ctx)
		require.NoError(t, err, "could not execute status request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Internal", func(t *testing.T) {
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/status",
			fixture:        nil,
			statusCode:     http.StatusInternalServerError,
		})

		_, err := client.Status(ctx)
		CheckStatusError(t, err, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	})
}

func TestDocuments(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.Document{}
		err := loadFixture("testdata/document.json", fixture)
		require.NoError(t, err, "could not load document fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/documents/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetDocument(ctx, fixture.ID.String())
		require.NoError(t, err, "could not execute get document request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.DocumentList{}
		err := loadFixture("testdata/document_list.json", fixture)
		require.NoError(t, err, "could not load document list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/documents",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.DocumentListQuery{}
		rep, err := client.ListDocuments(ctx, query)
		require.NoError(t, err, "could not execute list documents request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})
}

func TestModels(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.Model{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/models/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetModel(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get model request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.ModelList{}
		err := loadFixture("testdata/model_list.json", fixture)
		require.NoError(t, err, "could not load model list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/models",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.ModelListQuery{}
		rep, err := client.ListModels(ctx, query)
		require.NoError(t, err, "could not execute list models request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.Model{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/models",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateModel(ctx, fixture)
		require.NoError(t, err, "could not execute create model request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.Model{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/models/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})
		rep, err := client.UpdateModel(ctx, fixture)
		require.NoError(t, err, "could not execute update model request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Model{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/models/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteModel(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete model request")
	})
}

func TestAgents(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		// Test the get method with a fixture
	})

	t.Run("List", func(t *testing.T) {
		// Test the list method with a fixture
	})

	t.Run("Create", func(t *testing.T) {
		// Test the create method with a fixture
	})

	t.Run("Update", func(t *testing.T) {
		// Test the update method with a fixture
	})

	t.Run("Delete", func(t *testing.T) {
		// Test the delete method
	})
}

func TestWorkflows(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		// Test the get method with a fixture
	})

	t.Run("List", func(t *testing.T) {
		// Test the list method with a fixture
	})

	t.Run("Create", func(t *testing.T) {
		// Test the create method with a fixture
	})

	t.Run("Update", func(t *testing.T) {
		// Test the update method with a fixture
	})

	t.Run("Delete", func(t *testing.T) {
		// Test the delete method
	})
}

func TestExperiments(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.Experiment{}
		err := loadFixture("testdata/experiment.json", fixture)
		require.NoError(t, err, "could not load experiment fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/experiments/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetExperiment(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get experiment request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.ExperimentList{}
		err := loadFixture("testdata/experiment.json", fixture)
		require.NoError(t, err, "could not load experiment list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/experiments",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.ListExperiments(ctx)
		require.NoError(t, err, "could not execute list experiments request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.Experiment{}
		err := loadFixture("testdata/experiment.json", fixture)
		require.NoError(t, err, "could not load experiment fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/experiments",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateExperiment(ctx, fixture)
		require.NoError(t, err, "could not execute create experiment request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.Experiment{}
		err := loadFixture("testdata/experiment.json", fixture)
		require.NoError(t, err, "could not load experiment fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/experiments/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdateExperiment(ctx, fixture)
		require.NoError(t, err, "could not execute update experiment request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Experiment{}
		err := loadFixture("testdata/experiment.json", fixture)
		require.NoError(t, err, "could not load experiment fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/experiments/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteExperiment(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete experiment request")
	})
}

func TestTasks(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.Task{}
		err := loadFixture("testdata/task.json", fixture)
		require.NoError(t, err, "could not load task fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/tasks/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetTask(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get task request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.TaskList{}
		err := loadFixture("testdata/task_list.json", fixture)
		require.NoError(t, err, "could not load task list fixture")

		experimentID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/experiments/" + experimentID.String() + "/tasks",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.ListTasks(ctx, experimentID)
		require.NoError(t, err, "could not execute list tasks request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.Task{}
		err := loadFixture("testdata/task.json", fixture)
		require.NoError(t, err, "could not load task fixture")

		experimentID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/experiments/" + experimentID.String() + "/tasks",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateTask(ctx, experimentID, fixture)
		require.NoError(t, err, "could not execute create task request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.Task{}
		err := loadFixture("testdata/task.json", fixture)
		require.NoError(t, err, "could not load task fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/tasks/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdateTask(ctx, fixture)
		require.NoError(t, err, "could not execute update task request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Task{}
		err := loadFixture("testdata/task.json", fixture)
		require.NoError(t, err, "could not load task fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/tasks/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteTask(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete task request")
	})
}

func TestTestCases(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.TestCase{}
		err := loadFixture("testdata/test_case.json", fixture)
		require.NoError(t, err, "could not load test case fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/testcases/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetTestCase(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get test case request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.TestCaseList{}
		err := loadFixture("testdata/test_case_list.json", fixture)
		require.NoError(t, err, "could not load test case list fixture")

		taskID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/tasks/" + taskID.String() + "/testcases",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.TestCaseListQuery{}
		rep, err := client.ListTestCases(ctx, taskID, query)
		require.NoError(t, err, "could not execute list test cases request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.TestCase{}
		err := loadFixture("testdata/test_case.json", fixture)
		require.NoError(t, err, "could not load test case fixture")

		taskID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/tasks/" + taskID.String() + "/testcases",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateTestCase(ctx, taskID, fixture)
		require.NoError(t, err, "could not execute create test case request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.TestCase{}
		err := loadFixture("testdata/test_case.json", fixture)
		require.NoError(t, err, "could not load test case fixture")
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/testcases/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})
		rep, err := client.UpdateTestCase(ctx, fixture)
		require.NoError(t, err, "could not execute update test case request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.TestCase{}
		err := loadFixture("testdata/test_case.json", fixture)
		require.NoError(t, err, "could not load test case fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/testcases/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteTestCase(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete test case request")
	})
}

func TestPromptTemplates(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.PromptTemplate{}
		err := loadFixture("testdata/prompt_template_list.json", fixture)
		require.NoError(t, err, "could not load prompt template fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/prompts/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetPromptTemplate(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get prompt template request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.PromptTemplateList{}
		err := loadFixture("testdata/prompt_template_list.json", fixture)
		require.NoError(t, err, "could not load prompt template list fixture")

		taskID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/tasks/" + taskID.String() + "/prompts",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.PromptTemplateListQuery{}
		rep, err := client.ListPromptTemplates(ctx, taskID, query)
		require.NoError(t, err, "could not execute list prompt templates request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.PromptTemplate{}
		err := loadFixture("testdata/prompt_template.json", fixture)
		require.NoError(t, err, "could not load prompt template fixture")

		taskID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/tasks/" + taskID.String() + "/prompts",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreatePromptTemplate(ctx, taskID, fixture)
		require.NoError(t, err, "could not execute create prompt template request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.PromptTemplate{}
		err := loadFixture("testdata/prompt_template.json", fixture)
		require.NoError(t, err, "could not load prompt template fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/prompts/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdatePromptTemplate(ctx, fixture)
		require.NoError(t, err, "could not execute update prompt template request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.PromptTemplate{}
		err := loadFixture("testdata/prompt_template.json", fixture)
		require.NoError(t, err, "could not load prompt template fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/prompts/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeletePromptTemplate(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete prompt template request")
	})
}

func TestRuns(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.Run{}
		err := loadFixture("testdata/run.json", fixture)
		require.NoError(t, err, "could not load run fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/runs/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetRun(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get run request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.RunList{}
		err := loadFixture("testdata/run_list.json", fixture)
		require.NoError(t, err, "could not load run list fixture")

		taskID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/tasks/" + taskID.String() + "/runs",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.RunListQuery{}
		rep, err := client.ListRuns(ctx, taskID, query)
		require.NoError(t, err, "could not execute list runs request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.CreateRunRequest{}
		err := loadFixture("testdata/create_run.json", fixture)
		require.NoError(t, err, "could not load run fixture")
		replyFixture := &api.Run{}
		err = loadFixture("testdata/run.json", replyFixture)
		require.NoError(t, err, "could not load run reply fixture")

		taskID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/tasks/" + taskID.String() + "/runs",
			fixture:        replyFixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateRun(ctx, taskID, fixture)
		require.NoError(t, err, "could not execute create run request")
		require.Equal(t, replyFixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.Run{}
		err := loadFixture("testdata/run.json", fixture)
		require.NoError(t, err, "could not load run fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/runs/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdateRun(ctx, fixture)
		require.NoError(t, err, "could not execute update run request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Run{}
		err := loadFixture("testdata/run.json", fixture)
		require.NoError(t, err, "could not load run fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/runs/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteRun(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete run request")
	})
}

func TestTaskTemplates(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		fixture := &api.TaskTemplateList{}
		err := loadFixture("testdata/task_template_list.json", fixture)
		require.NoError(t, err, "could not load task template list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/tasktemplates",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.TaskTemplateListQuery{}
		rep, err := client.ListTaskTemplates(ctx, query)
		require.NoError(t, err, "could not execute list task templates request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})
}

type testServerConfig struct {
	expectedMethod string
	expectedPath   string
	statusCode     int
	fixture        any
}

func testServer(t *testing.T, conf *testServerConfig) (*httptest.Server, api.Client) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != conf.expectedMethod {
			http.Error(w, fmt.Sprintf("expected method %s got %s", conf.expectedMethod, r.Method), http.StatusExpectationFailed)
			return
		}

		if r.URL.Path != conf.expectedPath {
			http.Error(w, fmt.Sprintf("expected path %s got %s", conf.expectedPath, r.URL.Path), http.StatusExpectationFailed)
			return
		}

		if conf.statusCode == 0 {
			conf.statusCode = http.StatusOK
		}

		w.Header().Add("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(conf.statusCode)
		json.NewEncoder(w).Encode(conf.fixture)
	}))

	// Ensure the server is closed when the test is complete
	t.Cleanup(ts.Close)

	client, err := api.New(ts.URL)
	require.NoError(t, err, "could not create api client")
	return ts, client
}

func loadFixture(path string, v any) (err error) {
	var f *os.File
	if f, err = os.Open(path); err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(v)
}

func CheckStatusError(t *testing.T, err error, code int, message string) {
	require.Error(t, err, "expected an error")

	serr, ok := err.(*api.StatusError)
	require.True(t, ok, "expected error to be a status error")

	require.Equal(t, code, serr.StatusCode, "unexpected status code")
	require.Equal(t, message, serr.Reply.Error, "unexpected status message")
}
