package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Checks that list_agents returns API DTOs or the compact projection in the same envelope.
func TestListAgentsToolReturnsAPIListAndCompactProjection(t *testing.T) {
	// Arrange a single row so both projections can be compared.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnListAgents = func(filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
		return mock.SliceCursor([]*models.Agent{{Name: "Example", Slug: "example", BaseModel: tidal.BaseModel{ID: id}}}), nil
	}

	// Exercise the full response and then request its compact form.
	result, err := ListAgentsTool(st).Handler(context.Background(), json.RawMessage(`{"name":"Example"}`))
	require.NoError(t, err)

	// Both responses should retain the same envelope and the correct projection.
	var full api.AgentList
	require.NoError(t, json.Unmarshal(result, &full))
	require.Len(t, full.Agents, 1)
	require.Equal(t, id, full.Agents[0].ID)
	require.NotNil(t, full.Page)

	result, err = ListAgentsTool(st).Handler(context.Background(), json.RawMessage(`{"compact":true}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"page":{"page_size":25},"agents":[{"id":"`+id.String()+`","name":"Example","slug":"example","description":""}]}`, string(result))
}

// Checks get_agent returns a single agent by ULID or slug and reports missing agents.
func TestGetAgentTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnRetrieveAgent = func(arg sql.NamedArg) (*models.Agent, error) {
		if arg.Name == "slug" && arg.Value == "missing" {
			return nil, tidal.ErrNotFound
		}
		return &models.Agent{Name: "Example", Slug: "example", BaseModel: tidal.BaseModel{ID: id}}, nil
	}

	for _, identifier := range []string{id.String(), "example"} {
		result, err := GetAgentTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"`+identifier+`"}`))
		require.NoError(t, err)
		var out api.Agent
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, id, out.ID)
		require.NotContains(t, string(result), `"agents"`)
	}

	_, err = GetAgentTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"missing"}`))
	require.ErrorContains(t, err, "resource not found")
	for _, raw := range []string{`{}`, `{"identifier":"example","name":"x"}`} {
		_, err = GetAgentTool(st).Handler(context.Background(), json.RawMessage(raw))
		require.Error(t, err, raw)
	}
}

// Checks list_agents is list-only: it no longer accepts an identifier and applies pagination.
func TestListAgentsToolIsListOnly(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnListAgents = func(filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
		return mock.SliceCursor([]*models.Agent{}), nil
	}

	_, err = ListAgentsTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"example"}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.RetrieveAgent)

	result, err := ListAgentsTool(st).Handler(context.Background(), json.RawMessage(`{"page_size":5,"offset":10}`))
	require.NoError(t, err)
	var out api.AgentList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, 5, out.Page.PageSize)
	require.Equal(t, 10, out.Page.Offset)
	require.NotNil(t, out.Agents)
}

// Checks that update_agent requires the selector envelope and rejects unknown patch fields.
func TestUpdateAgentToolUsesPatchEnvelope(t *testing.T) {
	tool := UpdateAgentTool(nil)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(tool.InputSchema, &schema))
	properties := schema["properties"].(map[string]any)
	require.Contains(t, properties, "identifier")
	require.Contains(t, properties, "agent")
	_, err := tool.Handler(context.Background(), json.RawMessage(`{"identifier":"agent","agent":{"unknown":true}}`))
	require.Error(t, err)
}

// Checks that update_agent returns the updated API model.
func TestUpdateAgentToolReturnsUpdatedModel(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	id := ulid.Make()
	backend.OnRetrieveAgent = func(sql.NamedArg) (*models.Agent, error) {
		return &models.Agent{
			BaseModel:   tidal.BaseModel{ID: id},
			Name:        "Original",
			Slug:        "original",
			Description: sql.NullString{String: "description", Valid: true},
		}, nil
	}
	backend.OnUpdateAgent = func(agent *models.Agent) error {
		require.Equal(t, id, agent.ID)
		require.Equal(t, "Renamed", agent.Name)
		return nil
	}

	result, err := UpdateAgentTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"original","agent":{"name":"Renamed"}}`))
	require.NoError(t, err)

	var out api.Agent
	require.NoError(t, json.Unmarshal(result, &out))
	require.Equal(t, id, out.ID)
	require.Equal(t, "Renamed", out.Name)
	require.Equal(t, "original", out.Slug)
	require.Equal(t, "description", out.Description)
	backend.AssertCalls(t, mock.UpdateAgent, 1)
}

// Checks that create_agent converts shared API input and returns the API response DTO.
func TestCreateAgentToolUsesAPIRequestAndResponse(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnCreateAgent = func(agent *models.Agent) (sql.Result, error) {
		require.Equal(t, "Sample Agent", agent.Name)
		require.Equal(t, "description", agent.Description.String)
		agent.ID = id
		agent.Slug = "sample-agent"
		return nil, nil
	}
	result, err := CreateAgentTool(st).Handler(context.Background(), json.RawMessage(`{"name":" Sample Agent ","description":" description "}`))
	require.NoError(t, err)
	var out api.Agent
	require.NoError(t, json.Unmarshal(result, &out))

	// Confirm the shared API response reflects normalization and the store-assigned identity.
	require.Equal(t, id, out.ID)
	require.Equal(t, "Sample Agent", out.Name)
	require.Equal(t, "sample-agent", out.Slug)
	require.Equal(t, "description", out.Description)
	backend.AssertCalls(t, mock.CreateAgent, 1)
}

// Checks invalid API values and response-only fields are rejected before persistence.
func TestCreateAgentToolRejectsInvalidAndUnknownFields(t *testing.T) {
	// Arrange a store that fails the test if invalid input reaches persistence.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	// Field validation should name the problem; response-only data should fail decoding.
	tool := CreateAgentTool(st)
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"name":" ","description":"description"}`))
	require.Error(t, err)
	require.Contains(t, err.Error(), "name")
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"name":"valid","description":"description","usage":{}}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.CreateAgent)
}

// Checks that persistence failures remain errors rather than tool successes.
func TestCreateAgentToolReturnsStoreErrors(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	backend.OnCreateAgent = func(*models.Agent) (sql.Result, error) { return nil, errors.New("store failed") }
	_, err = CreateAgentTool(st).Handler(context.Background(), json.RawMessage(`{"name":"valid","description":"description"}`))
	require.ErrorContains(t, err, "store failed")
}
