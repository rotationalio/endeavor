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

	"go.rtnl.ai/endeavor/pkg/api/v1"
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

func TestProviderLLM(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		// Test the get method with a fixture
	})
}

func TestModels(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.LLM{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/llms/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetLLM(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get model request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.LLMList{}
		err := loadFixture("testdata/model_list.json", fixture)
		require.NoError(t, err, "could not load model list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/llms",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.LLMListQuery{}
		rep, err := client.ListLLMs(ctx, query)
		require.NoError(t, err, "could not execute list models request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.LLM{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/llms",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateLLM(ctx, fixture)
		require.NoError(t, err, "could not execute create model request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.LLM{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/llms/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})
		rep, err := client.UpdateLLM(ctx, fixture)
		require.NoError(t, err, "could not execute update model request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.LLM{}
		err := loadFixture("testdata/model.json", fixture)
		require.NoError(t, err, "could not load model fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/llms/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteLLM(ctx, fixture.ID)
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

		agentID := ulid.Make()
		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/agents/" + agentID.String() + "/tasks",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.ListTasks(ctx, agentID)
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
			expectedPath:   "/v1/agents/" + experimentID.String() + "/tasks",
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

func TestUsers(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.User{}
		err := loadFixture("testdata/user.json", fixture)
		require.NoError(t, err, "could not load user fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/users/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetUser(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get user request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.UserList{}
		err := loadFixture("testdata/user_list.json", fixture)
		require.NoError(t, err, "could not load user list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/users",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.UserListQuery{}
		rep, err := client.ListUsers(ctx, query)
		require.NoError(t, err, "could not execute list users request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.User{}
		err := loadFixture("testdata/user.json", fixture)
		require.NoError(t, err, "could not load user fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/users",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateUser(ctx, fixture)
		require.NoError(t, err, "could not execute create user request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.User{}
		err := loadFixture("testdata/user.json", fixture)
		require.NoError(t, err, "could not load user fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/users/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdateUser(ctx, fixture)
		require.NoError(t, err, "could not execute update user request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Run{}
		err := loadFixture("testdata/user.json", fixture)
		require.NoError(t, err, "could not load user fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/users/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteUser(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete user request")
	})
}

func TestIntegrations(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		fixture := &api.Integration{}
		err := loadFixture("testdata/integration.json", fixture)
		require.NoError(t, err, "could not load integration fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/integrations/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetIntegration(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get integration request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("List", func(t *testing.T) {
		fixture := &api.IntegrationList{}
		err := loadFixture("testdata/integration_list.json", fixture)
		require.NoError(t, err, "could not load integration list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/integrations",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.IntegrationListQuery{}
		rep, err := client.ListIntegrations(ctx, query)
		require.NoError(t, err, "could not execute list integrations request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.Integration{}
		err := loadFixture("testdata/integration.json", fixture)
		require.NoError(t, err, "could not load integration fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/integrations",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateIntegration(ctx, fixture)
		require.NoError(t, err, "could not execute create integration request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.Integration{}
		err := loadFixture("testdata/integration.json", fixture)
		require.NoError(t, err, "could not load integration fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/integrations/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdateIntegration(ctx, fixture)
		require.NoError(t, err, "could not execute update integration request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Integration{}
		err := loadFixture("testdata/integration.json", fixture)
		require.NoError(t, err, "could not load integration fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/integrations/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteIntegration(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete integration request")
	})
}

func TestNotifications(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		fixture := &api.NotificationList{}
		err := loadFixture("testdata/notification_list.json", fixture)
		require.NoError(t, err, "could not load notification list fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/notifications",
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		query := &api.NotificationListQuery{}
		rep, err := client.ListNotifications(ctx, query)
		require.NoError(t, err, "could not execute list notifications request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Create", func(t *testing.T) {
		fixture := &api.Notification{}
		err := loadFixture("testdata/notification.json", fixture)
		require.NoError(t, err, "could not load notification fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPost,
			expectedPath:   "/v1/notifications",
			fixture:        fixture,
			statusCode:     http.StatusCreated,
		})

		rep, err := client.CreateNotification(ctx, fixture)
		require.NoError(t, err, "could not execute create notification request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Get", func(t *testing.T) {
		fixture := &api.Notification{}
		err := loadFixture("testdata/notification.json", fixture)
		require.NoError(t, err, "could not load notification fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodGet,
			expectedPath:   "/v1/notifications/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.GetNotification(ctx, fixture.ID)
		require.NoError(t, err, "could not execute get notification request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Update", func(t *testing.T) {
		fixture := &api.Notification{}
		err := loadFixture("testdata/notification.json", fixture)
		require.NoError(t, err, "could not load notification fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodPut,
			expectedPath:   "/v1/notifications/" + fixture.ID.String(),
			fixture:        fixture,
			statusCode:     http.StatusOK,
		})

		rep, err := client.UpdateNotification(ctx, fixture)
		require.NoError(t, err, "could not execute update notification request")
		require.Equal(t, fixture, rep, "expected reply to be equal to the fixture")
	})

	t.Run("Delete", func(t *testing.T) {
		fixture := &api.Notification{}
		err := loadFixture("testdata/notification.json", fixture)
		require.NoError(t, err, "could not load notification fixture")

		_, client := testServer(t, &testServerConfig{
			expectedMethod: http.MethodDelete,
			expectedPath:   "/v1/notifications/" + fixture.ID.String(),
			fixture:        nil,
			statusCode:     http.StatusNoContent,
		})

		err = client.DeleteNotification(ctx, fixture.ID)
		require.NoError(t, err, "could not execute delete notification request")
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
