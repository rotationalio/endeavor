package server_test

import (
	"net/http"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/ulid"
)

// Confirms the HTTP adapter and shared operation persist typed BAO data together.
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

	// Create through the HTTP route and decode its API response.
	recorder := s.Request(http.MethodPost, "/v2/agents", body)
	s.Require().Equal(http.StatusCreated, recorder.Code)
	var created api.Agent
	s.DecodeJSON(recorder, &created)

	// Confirm the nested writable fields survived API conversion and storage.
	s.Require().NotNil(created.BAO)
	s.Equal("Improve service reliability", created.BAO.Objectives)
	s.Equal([]string{"platform operators"}, created.BAO.EndUsers)
	kpis := created.BAO.DecodeKPIs()
	s.Require().Len(kpis, 1)
	s.Equal("p95 latency under 200ms", kpis[0].Criteria)
	s.Equal("created", kpis[0].Status.String())
	sponsor := created.BAO.DecodeSponsor()
	s.Require().NotNil(sponsor)
	s.Equal("Platform Team", sponsor.Name)
	s.Equal("platform@example.com", sponsor.Email)
}

// Confirms each v2 agent endpoint uses the shared agent operations.
func (s *ServerTestSuite) TestV2AgentsEndpoints() {
	// Prepare a unique agent selector and share the created record across sequential endpoint checks.
	selector := strings.ToLower("agent-" + ulid.Make().String())
	var created api.Agent

	// Create the record used by the remaining endpoint subtests.
	s.Run("create", func() {
		response := s.Request(http.MethodPost, "/v2/agents", map[string]any{
			"name": selector, "slug": selector, "description": "before",
		})
		s.Require().Equal(http.StatusCreated, response.Code)
		s.DecodeJSON(response, &created)
	})

	// Confirm list includes the created record.
	s.Run("list", func() {
		response := s.Request(http.MethodGet, "/v2/agents", nil)
		s.Require().Equal(http.StatusOK, response.Code)
		var listed api.AgentList
		s.DecodeJSON(response, &listed)
		s.Require().NotEmpty(listed.Agents)
		found := false
		for _, agent := range listed.Agents {
			if agent.ID == created.ID {
				found = true
				break
			}
		}
		s.True(found)
	})

	// Confirm retrieve returns the created record.
	s.Run("retrieve", func() {
		response := s.Request(http.MethodGet, "/v2/agents/"+created.ID.String(), nil)
		s.Require().Equal(http.StatusOK, response.Code)
		var retrieved api.Agent
		s.DecodeJSON(response, &retrieved)
		s.Equal(created.ID, retrieved.ID)
	})

	// Confirm PATCH changes included fields while preserving omitted fields.
	s.Run("patch", func() {
		response := s.Request(http.MethodPatch, "/v2/agents/"+created.ID.String(), map[string]any{
			"description": "patched",
		})
		s.Require().Equal(http.StatusOK, response.Code)
		var patched api.Agent
		s.DecodeJSON(response, &patched)
		s.Equal(created.Name, patched.Name)
		s.Equal(created.Slug, patched.Slug)
		s.Equal("patched", patched.Description)
	})

	// Confirm PUT replaces the writable representation while preserving identity.
	s.Run("put", func() {
		response := s.Request(http.MethodPut, "/v2/agents/"+created.ID.String(), map[string]any{
			"name": selector, "description": "replaced",
		})
		s.Require().Equal(http.StatusOK, response.Code)
		var replaced api.Agent
		s.DecodeJSON(response, &replaced)
		s.Equal(created.ID, replaced.ID)
		s.Equal("replaced", replaced.Description)
	})

	// Confirm delete removes the record.
	s.Run("delete", func() {
		response := s.Request(http.MethodDelete, "/v2/agents/"+created.ID.String(), nil)
		s.Require().Equal(http.StatusNoContent, response.Code)
		missingResponse := s.Request(http.MethodGet, "/v2/agents/"+created.ID.String(), nil)
		s.Equal(http.StatusNotFound, missingResponse.Code)
	})
}

// Confirms invalid input and missing resources produce the expected HTTP responses.
func (s *ServerTestSuite) TestV2AgentsErrors() {
	// Reject a create request that omits a required description.
	s.Run("create/invalid", func() {
		response := s.Request(http.MethodPost, "/v2/agents", map[string]any{"name": "missing-description"})
		s.Require().Equal(http.StatusUnprocessableEntity, response.Code)
	})

	// Use standard Gin binding, which ignores fields not declared by the request type.
	s.Run("create/unknown-field", func() {
		selector := strings.ToLower("unknown-field-" + ulid.Make().String())
		response := s.Request(http.MethodPost, "/v2/agents", map[string]any{
			"name": selector, "slug": selector, "description": "example", "usage": map[string]any{},
		})
		s.Require().Equal(http.StatusCreated, response.Code)
	})

	// Report a valid but absent ULID as not found.
	s.Run("retrieve/not-found", func() {
		missingID := ulid.Make().String()
		response := s.Request(http.MethodGet, "/v2/agents/"+missingID, nil)
		s.Equal(http.StatusNotFound, response.Code)
	})
}
