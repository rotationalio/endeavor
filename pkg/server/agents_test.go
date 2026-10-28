package server_test

import (
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
)

// Confirms the HTTP handler persists an agent together with its BAO.
func (s *ServerTestSuite) TestCreateAgentWithBAO() {
	body := map[string]any{
		"name":        "Reliable Agent",
		"description": "An agent focused on service reliability",
		"bao": map[string]any{
			"objectives": "Improve service reliability",
			"kpis": []map[string]any{{
				"criteria": "p95 latency under 200ms",
				"status":   "created",
			}},
			"end_users": []string{"platform operators"},
			"sponsor": map[string]any{
				"user_id": "01ARZ3NDEKTSV4RRFFQ69G5FAV",
				"name":    "Platform Team",
				"email":   "platform@example.com",
			},
		},
	}

	recorder := s.Request(http.MethodPost, "/v2/agents", body)
	s.Require().Equal(http.StatusCreated, recorder.Code)

	var created api.Agent
	s.DecodeJSON(recorder, &created)
	s.Require().NotNil(created.BAO)
	s.Equal("Improve service reliability", created.BAO.Objectives)
	s.Equal([]string{"platform operators"}, created.BAO.EndUsers)

	kpis := created.BAO.DecodeKPIs()
	s.Require().Len(kpis, 1)
	s.Equal("p95 latency under 200ms", kpis[0].Criteria)
	s.Equal(enum.TaskStatusCreated, kpis[0].Status)

	sponsor := created.BAO.DecodeSponsor()
	s.Require().NotNil(sponsor)
	s.Equal("Platform Team", sponsor.Name)
	s.Equal("platform@example.com", sponsor.Email)
}

// TestV2AgentsEndpoints tests all agent endpoints.
func (s *ServerTestSuite) TestV2AgentsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 agent endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2AgentsErrors tests error handling for agent endpoints.
func (s *ServerTestSuite) TestV2AgentsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 agent endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}
