package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks that list_tasks is a registered canonical name.
func TestListTasksToolIsRegistered(t *testing.T) {
	name, err := ParseName("list_tasks")
	require.NoError(t, err)
	require.Equal(t, ListTasksToolName, name)
	require.NoError(t, Registry{ListTasksTool(nil)}.Validate())
}

// Checks that list_tasks scopes to the agent and returns full and compact projections.
func TestListTasksToolReturnsAPIListAndCompactProjection(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	agentID, taskID := ulid.Make(), ulid.Make()
	backend.OnAgentExists = func(arg sql.NamedArg) (ulid.ULID, error) {
		require.Equal(t, "slug", arg.Name)
		require.Equal(t, "my-agent", arg.Value)
		return agentID, nil
	}
	backend.OnListTasks = func(filter.ListFilter) (tidal.Cursor[*models.Task], error) {
		return mock.SliceCursor([]*models.Task{{
			BaseModel: tidal.BaseModel{ID: taskID}, AgentID: agentID,
			Name: "Summarize", Slug: "summarize", Status: enum.TaskStateDraft,
		}}), nil
	}

	result, err := ListTasksTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","state":"draft"}`))
	require.NoError(t, err)
	var full api.TaskList
	require.NoError(t, json.Unmarshal(result, &full))
	require.Len(t, full.Tasks, 1)
	require.Equal(t, taskID, full.Tasks[0].ID)
	require.Equal(t, enum.TaskStateDraft, full.Tasks[0].Status)
	require.NotNil(t, full.Page)

	result, err = ListTasksTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","compact":true}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"page":{"page_size":25},"tasks":[{"id":"`+taskID.String()+`","name":"Summarize","slug":"summarize","description":"","status":"draft"}]}`, string(result))
}

// Checks get_task retrieval, ownership enforcement, and required arguments.
func TestGetTaskTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	agentID, taskID := ulid.Make(), ulid.Make()
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return agentID, nil }
	backend.OnRetrieveTask = func(sql.NamedArg) (*models.Task, error) {
		// Preloaded associations keep the store from fetching the agent and counts.
		return &models.Task{
			BaseModel: tidal.BaseModel{ID: taskID}, AgentID: agentID, Name: "Summarize", Slug: "summarize",
			Agent: &models.Agent{Name: "My Agent"}, Info: &models.TaskInfo{},
		}, nil
	}

	for _, identifier := range []string{"summarize", taskID.String()} {
		result, err := GetTaskTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","identifier":"`+identifier+`"}`))
		require.NoError(t, err)
		var out api.Task
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, taskID, out.ID)
		require.NotContains(t, string(result), `"tasks"`)
	}

	// A task owned by a different agent is not returned.
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Make(), nil }
	_, err = GetTaskTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"other","identifier":"summarize"}`))
	require.Error(t, err)

	// A missing task is reported as not found.
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return agentID, nil }
	backend.OnRetrieveTask = func(sql.NamedArg) (*models.Task, error) { return nil, tidal.ErrNotFound }
	_, err = GetTaskTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","identifier":"nope"}`))
	require.ErrorContains(t, err, "resource not found")

	for _, raw := range []string{`{}`, `{"agent":"my-agent"}`, `{"identifier":"summarize"}`, `{"agent":"a","identifier":"s","name":"x"}`} {
		_, err = GetTaskTool(st).Handler(context.Background(), json.RawMessage(raw))
		require.Error(t, err, raw)
	}
}

// Checks list_tasks no longer accepts an identifier and applies pagination.
func TestListTasksToolIsListOnly(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Make(), nil }
	backend.OnListTasks = func(filter.ListFilter) (tidal.Cursor[*models.Task], error) {
		return mock.SliceCursor([]*models.Task{}), nil
	}

	_, err = ListTasksTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"a","identifier":"t"}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.RetrieveTask)

	result, err := ListTasksTool(st).Handler(context.Background(), json.RawMessage(`{"agent":"a","page_size":3,"offset":6}`))
	require.NoError(t, err)
	var out api.TaskList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, 3, out.Page.PageSize)
	require.Equal(t, 6, out.Page.Offset)
}

// Checks invalid input is rejected before touching the store.
func TestListTasksToolRejectsInvalidInput(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	tool := ListTasksTool(st)
	for _, raw := range []string{
		`{}`,
		`{"agent":"my-agent","state":"bogus"}`,
		`{"agent":"my-agent","unknown":true}`,
	} {
		_, err = tool.Handler(context.Background(), json.RawMessage(raw))
		require.Error(t, err, raw)
	}
	backend.AssertNotCalled(t, mock.ListTasks)
}

// Checks that create_task converts shared API input, scopes to the agent, and returns the API DTO.
func TestCreateTaskToolUsesAPIRequestAndResponse(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	agentID, taskID := ulid.Make(), ulid.Make()
	backend.OnAgentExists = func(arg sql.NamedArg) (ulid.ULID, error) {
		require.Equal(t, "my-agent", arg.Value)
		return agentID, nil
	}
	backend.OnCreateTask = func(task *models.Task) (sql.Result, error) {
		require.Equal(t, agentID, task.AgentID)
		require.Equal(t, "Summarize", task.Name)
		require.Equal(t, "does summaries", task.Description.String)
		task.ID = taskID
		task.Slug = "summarize"
		return nil, nil
	}

	result, err := CreateTaskTool(st).Handler(context.Background(),
		json.RawMessage(`{"agent":"my-agent","task":{"name":" Summarize ","description":" does summaries "}}`))
	require.NoError(t, err)
	var out api.Task
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, taskID, out.ID)
	require.Equal(t, agentID, out.AgentID)
	require.Equal(t, "Summarize", out.Name)
	require.Equal(t, "summarize", out.Slug)
	require.Equal(t, "does summaries", out.Description)
	backend.AssertCalls(t, mock.CreateTask, 1)
}

// Checks invalid values and response-only fields are rejected before persistence.
func TestCreateTaskToolRejectsInvalidAndUnknownFields(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	tool := CreateTaskTool(st)
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","task":{"name":" ","description":"d"}}`))
	require.ErrorContains(t, err, "name")
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","task":{"name":"n","description":" "}}`))
	require.ErrorContains(t, err, "description")
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","task":{"name":"n","description":"d","status":"draft"}}`))
	require.Error(t, err)
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"task":{"name":"n","description":"d"},"extra":1}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.CreateTask)
}

// Checks a missing agent and store failures surface as errors.
func TestCreateTaskToolReturnsAgentAndStoreErrors(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Zero, tidal.ErrNotFound }

	raw := json.RawMessage(`{"agent":"missing","task":{"name":"n","description":"d"}}`)
	_, err = CreateTaskTool(st).Handler(context.Background(), raw)
	require.ErrorContains(t, err, "resource not found")
	backend.AssertNotCalled(t, mock.CreateTask)
}

// Checks that update_task requires the selector envelope and rejects unknown patch fields.
func TestUpdateTaskToolUsesPatchEnvelope(t *testing.T) {
	tool := UpdateTaskTool(nil)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(tool.InputSchema, &schema))
	properties := schema["properties"].(map[string]any)
	require.Contains(t, properties, "agent")
	require.Contains(t, properties, "identifier")
	require.Contains(t, properties, "task")
	_, err := tool.Handler(context.Background(), json.RawMessage(`{"agent":"a","identifier":"t","task":{"status":"draft"}}`))
	require.Error(t, err)
}

// updateTaskStore arranges a store holding one task owned by the returned agent.
func updateTaskStore(t *testing.T) (*store.Store, *mock.Store, ulid.ULID, ulid.ULID) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })
	agentID, taskID := ulid.Make(), ulid.Make()
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return agentID, nil }
	backend.OnRetrieveTask = func(sql.NamedArg) (*models.Task, error) {
		return &models.Task{
			BaseModel: tidal.BaseModel{ID: taskID}, AgentID: agentID, Name: "Summarize", Slug: "summarize",
			Description: sql.NullString{String: "old", Valid: true}, Status: enum.TaskStateExperimenting,
			Agent: &models.Agent{Name: "My Agent"}, Info: &models.TaskInfo{},
		}, nil
	}
	return st, backend, agentID, taskID
}

// Checks that update_task patches supplied fields and preserves server-owned ones.
func TestUpdateTaskToolPatchesFieldsAndPreservesServerOwned(t *testing.T) {
	st, backend, agentID, taskID := updateTaskStore(t)
	backend.OnUpdateTask = func(task *models.Task) error {
		require.Equal(t, taskID, task.ID)
		require.Equal(t, agentID, task.AgentID)
		require.Equal(t, enum.TaskStateExperimenting, task.Status)
		require.Equal(t, "Renamed", task.Name)
		require.Equal(t, "old", task.Description.String)
		return nil
	}

	result, err := UpdateTaskTool(st).Handler(context.Background(),
		json.RawMessage(`{"agent":"my-agent","identifier":"summarize","task":{"name":" Renamed "}}`))
	require.NoError(t, err)
	var out api.Task
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, taskID, out.ID)
	require.Equal(t, "Renamed", out.Name)
	require.Equal(t, "old", out.Description)
	require.Equal(t, enum.TaskStateExperimenting, out.Status)
	backend.AssertCalls(t, mock.UpdateTask, 1)
}

// Checks empty updates, invalid values, and tasks owned by another agent never reach persistence.
func TestUpdateTaskToolRejectsInvalidAndSkipsNoops(t *testing.T) {
	st, backend, _, taskID := updateTaskStore(t)
	tool := UpdateTaskTool(st)

	// An empty patch returns the current task without writing.
	result, err := tool.Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","identifier":"summarize","task":{}}`))
	require.NoError(t, err)
	var out api.Task
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, taskID, out.ID)
	require.Equal(t, "Summarize", out.Name)
	require.Equal(t, enum.TaskStateExperimenting, out.Status)

	_, err = tool.Handler(context.Background(), json.RawMessage(`{"agent":"my-agent","identifier":"summarize","task":{"name":" "}}`))
	require.ErrorContains(t, err, "name")

	// A different agent owns the stored task, so it appears missing.
	backend.OnAgentExists = func(sql.NamedArg) (ulid.ULID, error) { return ulid.Make(), nil }
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"agent":"other","identifier":"summarize","task":{"name":"x"}}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.UpdateTask)
}
