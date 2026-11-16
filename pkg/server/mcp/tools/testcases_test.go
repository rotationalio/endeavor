package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks that list_test_cases is a registered canonical name.
func TestListTestCasesToolIsRegistered(t *testing.T) {
	name, err := ParseName("list_test_cases")
	require.NoError(t, err)
	require.Equal(t, ListTestCasesToolName, name)
	require.NoError(t, Registry{ListTestCasesTool(nil)}.Validate())
}

// Checks that an unscoped list attaches latest versions and supports the compact projection.
func TestListTestCasesToolReturnsAPIListAndCompactProjection(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	caseID, versionID := ulid.Make(), ulid.Make()
	backend.OnListTestCases = func(filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
		return mock.SliceCursor([]*models.TestCase{{BaseModel: tidal.BaseModel{ID: caseID}, Title: "Greeting"}}), nil
	}
	backend.OnRetrieveLatestTestCaseVersion = func(id ulid.ULID) (*models.TestCaseVersion, error) {
		require.Equal(t, caseID, id)
		return &models.TestCaseVersion{ID: versionID, Version: 3}, nil
	}

	result, err := ListTestCasesTool(st).Handler(context.Background(), json.RawMessage(`{}`))
	require.NoError(t, err)
	var full api.TestCaseList
	require.NoError(t, json.Unmarshal(result, &full))
	require.Len(t, full.TestCases, 1)
	require.Equal(t, caseID, full.TestCases[0].ID)
	require.Equal(t, versionID, full.TestCases[0].Latest.ID)
	require.NotNil(t, full.Page)

	result, err = ListTestCasesTool(st).Handler(context.Background(), json.RawMessage(`{"compact":true}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"page":{"page_size":25},"testcases":[{"id":"`+caseID.String()+`","title":"Greeting","description":"","latest_version_id":"`+versionID.String()+`","latest_version":3}]}`, string(result))
}

// Checks that a test case without versions is listed without a latest version.
func TestListTestCasesToolHandlesMissingVersions(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	caseID := ulid.Make()
	backend.OnListTestCases = func(filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
		return mock.SliceCursor([]*models.TestCase{{BaseModel: tidal.BaseModel{ID: caseID}, Title: "Empty"}}), nil
	}
	backend.OnRetrieveLatestTestCaseVersion = func(ulid.ULID) (*models.TestCaseVersion, error) {
		return nil, tidal.ErrNotFound
	}

	result, err := ListTestCasesTool(st).Handler(context.Background(), json.RawMessage(`{"compact":true}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"page":{"page_size":25},"testcases":[{"id":"`+caseID.String()+`","title":"Empty","description":""}]}`, string(result))
}

// Checks that the task selector routes to the task-scoped store query.
func TestListTestCasesToolScopesByTask(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnListTestCasesForTask = func(arg sql.NamedArg, _ filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
		require.Equal(t, "my-task", arg.Value)
		return mock.SliceCursor([]*models.TestCase{}), nil
	}

	result, err := ListTestCasesTool(st).Handler(context.Background(), json.RawMessage(`{"task":"my-task"}`))
	require.NoError(t, err)
	var out api.TestCaseList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Empty(t, out.TestCases)
}

// Checks get_test_case retrieval by ULID, including the latest version, and not-found handling.
func TestGetTestCaseTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	caseID, versionID := ulid.Make(), ulid.Make()
	backend.OnRetrieveTestCase = func(id ulid.ULID) (*models.TestCase, error) {
		require.Equal(t, caseID, id)
		return &models.TestCase{
			BaseModel: tidal.BaseModel{ID: caseID}, Title: "Greeting",
			Latest: &models.TestCaseVersion{ID: versionID, Version: 2},
		}, nil
	}

	result, err := GetTestCaseTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"`+caseID.String()+`"}`))
	require.NoError(t, err)
	var out api.TestCase
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, caseID, out.ID)
	require.Equal(t, versionID, out.Latest.ID)
	require.NotContains(t, string(result), `"testcases"`)

	backend.OnRetrieveTestCase = func(ulid.ULID) (*models.TestCase, error) { return nil, tidal.ErrNotFound }
	_, err = GetTestCaseTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"`+ulid.Make().String()+`"}`))
	require.ErrorContains(t, err, "resource not found")

	for _, raw := range []string{`{}`, `{"identifier":"not-a-ulid"}`, `{"identifier":"` + caseID.String() + `","task":"t"}`} {
		_, err = GetTestCaseTool(st).Handler(context.Background(), json.RawMessage(raw))
		require.Error(t, err, raw)
	}
}

// Checks list_test_cases no longer accepts an identifier and applies pagination.
func TestListTestCasesToolIsListOnly(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnListTestCases = func(filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
		return mock.SliceCursor([]*models.TestCase{}), nil
	}

	_, err = ListTestCasesTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"`+ulid.Make().String()+`"}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.RetrieveTestCase)

	result, err := ListTestCasesTool(st).Handler(context.Background(), json.RawMessage(`{"page_size":4,"offset":8}`))
	require.NoError(t, err)
	var out api.TestCaseList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, 4, out.Page.PageSize)
	require.Equal(t, 8, out.Page.Offset)
}

// Checks invalid selectors and arguments are rejected before touching the store.
func TestListTestCasesToolRejectsInvalidInput(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	tool := ListTestCasesTool(st)
	for _, raw := range []string{
		`{"agent":"a","task":"t"}`,
		`{"task":"Not A Slug!"}`,
		`{"unknown":true}`,
	} {
		_, err = tool.Handler(context.Background(), json.RawMessage(raw))
		require.Error(t, err, raw)
	}
	backend.AssertNotCalled(t, mock.ListTestCases)
	backend.AssertNotCalled(t, mock.RetrieveTestCase)
}

// createTestCaseStore arranges a store that accepts creates and returns the created test case.
func createTestCaseStore(t *testing.T) (*store.Store, *mock.Store, ulid.ULID, ulid.ULID) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })
	caseID, versionID := ulid.Make(), ulid.Make()
	var createdTitle string
	var latestVersion *models.TestCaseVersion
	backend.OnCreateTestCase = func(tc *models.TestCase) (sql.Result, error) {
		tc.ID = caseID
		createdTitle = tc.Title
		return nil, nil
	}
	backend.OnCreateTestCaseVersion = func(tv *models.TestCaseVersion) (sql.Result, error) {
		require.Equal(t, caseID, tv.TestCaseID)
		tv.ID = versionID
		latestVersion = tv
		return nil, nil
	}
	backend.OnRetrieveTestCase = func(id ulid.ULID) (*models.TestCase, error) {
		require.Equal(t, caseID, id)
		return &models.TestCase{BaseModel: tidal.BaseModel{ID: caseID}, Title: createdTitle, Latest: latestVersion}, nil
	}
	return st, backend, caseID, versionID
}

// Confirms MCP exposes canonical context fields and hides the HTTP convenience
// field context_json.
func TestCreateTestCaseToolSchema(t *testing.T) {
	tool := CreateTestCaseTool(nil)
	require.NoError(t, Registry{tool}.Validate())
	var schema map[string]any
	require.NoError(t, json.Unmarshal(tool.InputSchema, &schema))
	require.Equal(t, []any{"title"}, schema["required"])
	properties := schema["properties"].(map[string]any)
	require.Equal(t, "string", properties["task_id"].(map[string]any)["type"])
	require.Contains(t, properties, "context")
	require.Contains(t, properties, "context_type")
	require.NotContains(t, properties, "context_json")
}

// Checks that create_test_case builds the case and its initial version from API input.
func TestCreateTestCaseToolCreatesWithVersion(t *testing.T) {
	st, backend, caseID, versionID := createTestCaseStore(t)
	taskID := ulid.Make()
	backend.OnTaskExists = func(arg sql.NamedArg) (ulid.ULID, error) { return taskID, nil }
	backend.OnCreateTaskTestCase = func(link *models.TaskTestCase) (sql.Result, error) {
		require.Equal(t, taskID, link.TaskID)
		require.Equal(t, caseID, link.TestCaseID)
		return nil, nil
	}

	raw := `{"title":" Greeting ","context":"hello","context_type":"text/plain","input_modality":["text"],"task_id":"` + taskID.String() + `"}`
	result, err := CreateTestCaseTool(st).Handler(context.Background(), json.RawMessage(raw))
	require.NoError(t, err)
	var out api.TestCase
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, caseID, out.ID)
	require.Equal(t, "Greeting", out.Title)
	require.NotNil(t, out.Latest)
	require.Equal(t, versionID, out.Latest.ID)
	backend.AssertCalls(t, mock.CreateTestCase, 1)
	backend.AssertCalls(t, mock.CreateTestCaseVersion, 1)
	backend.AssertCalls(t, mock.CreateTaskTestCase, 1)
}

// Checks that a title-only request creates a test case without a version.
func TestCreateTestCaseToolCreatesWithoutVersion(t *testing.T) {
	st, backend, caseID, _ := createTestCaseStore(t)

	result, err := CreateTestCaseTool(st).Handler(context.Background(), json.RawMessage(`{"title":"Bare"}`))
	require.NoError(t, err)
	var out api.TestCase
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, caseID, out.ID)
	require.Equal(t, "Bare", out.Title)
	require.Nil(t, out.Latest)
	backend.AssertCalls(t, mock.CreateTestCase, 1)
	backend.AssertNotCalled(t, mock.CreateTestCaseVersion)
}

// Checks invalid values are rejected before anything is persisted.
func TestCreateTestCaseToolRejectsInvalidInput(t *testing.T) {
	st, backend, _, _ := createTestCaseStore(t)
	tool := CreateTestCaseTool(st)

	for raw, want := range map[string]string{
		`{"title":" "}`: "title",
		`{"title":"t","context":"x","context_type":"text/plain"}`:        "input_modality",
		`{"title":"t","input_modality":["bogus"]}`:                       "input_modality",
		`{"title":"t","input_modality":["text"],"task_id":"nope"}`:       "task_id",
		`{"title":"t","experiment_id":"` + ulid.Make().String() + `"}`:   "experiment_id",
		`{"title":"t","input_modality":["image"]}`:                       "attachments",
		`{"title":"t","input_modality":["text"],"attachments":["nope"]}`: "attachments",
	} {
		_, err := tool.Handler(context.Background(), json.RawMessage(raw))
		require.ErrorContains(t, err, want, raw)
	}
	_, err := tool.Handler(context.Background(), json.RawMessage(`{"title":"t","unknown":true}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.CreateTestCase)
}

// Checks a missing task is reported as not found without creating anything.
func TestCreateTestCaseToolRejectsMissingTask(t *testing.T) {
	st, backend, _, _ := createTestCaseStore(t)
	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Zero, tidal.ErrNotFound }

	raw := `{"title":"t","input_modality":["text"],"task_id":"` + ulid.Make().String() + `"}`
	_, err := CreateTestCaseTool(st).Handler(context.Background(), json.RawMessage(raw))
	require.ErrorContains(t, err, "resource not found")
	backend.AssertNotCalled(t, mock.CreateTestCase)
}
