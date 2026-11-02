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

// Checks identifier retrieval and rejects ambiguous identifier-plus-filter input.
func TestListAgentsToolRetrievesOneAndRejectsConflictingSelectors(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()
	id := ulid.Make()
	backend.OnRetrieveAgent = func(arg sql.NamedArg) (*models.Agent, error) {
		require.Equal(t, "id", arg.Name)
		require.Equal(t, id, arg.Value)
		return &models.Agent{Name: "Example", Slug: "example", BaseModel: tidal.BaseModel{ID: id}}, nil
	}

	// A ULID selects the retrieve path; adding a list filter must be rejected.
	result, err := ListAgentsTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"`+id.String()+`","compact":true}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"page":null,"agents":[{"id":"`+id.String()+`","name":"Example","slug":"example","description":""}]}`, string(result))

	_, err = ListAgentsTool(st).Handler(context.Background(), json.RawMessage(`{"identifier":"example","name":"Example"}`))
	require.Error(t, err)
	backend.AssertCalls(t, mock.RetrieveAgent, 1)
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

// Checks strict decoding rejects non-objects, unknown fields, and trailing JSON.
func TestTypedDecoderRejectsInvalidObjects(t *testing.T) {
	type input struct {
		Name string `json:"name"`
	}
	for _, raw := range []string{"", "null", "[]", `{"name":"ok","extra":true}`, `{"name":"ok"} {}`} {
		_, err := decodeInput[input](json.RawMessage(raw))
		require.Error(t, err, raw)
	}
	got, err := decodeInput[input](json.RawMessage(`{"name":"ok"}`))
	require.NoError(t, err)
	require.Equal(t, "ok", got.Name)
}
