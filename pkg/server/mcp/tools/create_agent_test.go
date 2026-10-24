package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Confirms input normalization, persistence, and the stable structured result shape.
func TestCreateAgentToolNormalizesThroughTheAPIModel(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	id := ulid.Make()
	// Simulate the store assigning the identity and generated slug on creation.
	backend.OnCreateAgent = func(agent *models.Agent) (sql.Result, error) {
		require.Equal(t, "Sample Agent", agent.Name)
		require.Equal(t, "description", agent.Description.String)
		agent.ID = id
		if agent.Slug == "" {
			agent.Slug = "sample-agent"
		}
		return nil, nil
	}

	tool := CreateAgentTool(st)
	result, err := tool.Handler(context.Background(), json.RawMessage(`{"name":" Sample Agent ","description":" description "}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"id":"`+id.String()+`","slug":"sample-agent","recommended_context":"/mcp/agent"}`, string(result))
	backend.AssertCalls(t, mock.CreateAgent, 1)
}

// Confirms BAO fields are normalized and mapped to the store model.
func TestCreateAgentToolMapsBAOToStoreModel(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	id := ulid.Make()
	backend.OnCreateAgent = func(agent *models.Agent) (sql.Result, error) {
		require.Nil(t, agent.BAO, "the store inserts the agent before its BAO")
		agent.ID = id
		agent.Slug = "reliable-agent"
		return nil, nil
	}
	backend.OnUpdateAgent = func(agent *models.Agent) error {
		require.NotNil(t, agent.BAO)
		require.Equal(t, "Improve service reliability", agent.BAO.Objectives)
		require.True(t, agent.BAO.KPIs.Valid)
		require.JSONEq(t, `[{"criteria":"p95 latency under 200ms","status":"created"}]`, string(agent.BAO.KPIs.JSONB))
		require.True(t, agent.BAO.EndUsers.Valid)
		require.Equal(t, []string{"platform operators"}, []string(agent.BAO.EndUsers.StringArray))
		require.True(t, agent.BAO.Sponsor.Valid)
		require.JSONEq(t, `{"user_id":"01ARZ3NDEKTSV4RRFFQ69G5FAV","name":"Platform Team","email":"platform@example.com"}`, string(agent.BAO.Sponsor.JSONB))
		return nil
	}

	tool := CreateAgentTool(st)
	result, err := tool.Handler(context.Background(), json.RawMessage(`{
		"name":"Reliable Agent",
		"description":"An agent for reliability work",
		"bao":{
			"objectives":" Improve service reliability ",
			"kpis":[{"criteria":"p95 latency under 200ms","status":"created"}],
			"end_users":["platform operators"],
			"sponsor":{"user_id":"01ARZ3NDEKTSV4RRFFQ69G5FAV","name":"Platform Team","email":"platform@example.com"}
		}
	}`))
	require.NoError(t, err)
	require.JSONEq(t, `{"id":"`+id.String()+`","slug":"reliable-agent","recommended_context":"/mcp/agent"}`, string(result))
	backend.AssertCalls(t, mock.CreateAgent, 1)
	backend.AssertCalls(t, mock.UpdateAgent, 1)
}

// Confirms invalid input is rejected before any write reaches the store backend.
func TestCreateAgentToolValidatesWithTheAPIModel(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	tool := CreateAgentTool(st)
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"name":" ","description":"description"}`))
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.CreateAgent)
}

// Confirms persistence failures are returned instead of being reported as success.
func TestCreateAgentToolPropagatesStoreErrors(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	backend.OnCreateAgent = func(*models.Agent) (sql.Result, error) {
		return nil, errors.New("store failed")
	}

	tool := CreateAgentTool(st)
	_, err = tool.Handler(context.Background(), json.RawMessage(`{"name":"valid","description":"description"}`))
	require.ErrorContains(t, err, "store failed")
}
