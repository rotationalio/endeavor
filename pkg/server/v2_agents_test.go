package server_test

import (
	"database/sql"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

var agentCreateOmit = []string{"id", "slug", "created", "modified", "usage_id", "bao", "info"}

func sampleAgentPayload() map[string]any {
	return mustCreatePayload(api.NewAgent(storesuite.NewAgent()), agentCreateOmit...)
}

func agentUpdatePayload(id ulid.ULID, name, description string) map[string]any {
	return map[string]any{
		"id":          id.String(),
		"name":        name,
		"description": description,
	}
}

func (s *v2APISuite) createAgentViaAPI() api.Agent {
	rec := s.Request(http.MethodPost, "/v2/agents", sampleAgentPayload())
	s.Equal(http.StatusCreated, rec.Code)
	var out api.Agent
	s.DecodeJSON(rec, &out)
	s.False(out.ID.IsZero())
	return out
}

func (s *v2APISuite) TestAgentList() {
	s.Run("Returns an empty list if no agents exist", func() {
		rec := s.Request(http.MethodGet, "/v2/agents", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.AgentList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Len(list.Agents, 0)
	})

	s.Run("Successfully returns a list of agents", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodGet, "/v2/agents", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.AgentList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Len(list.Agents, 1)
		s.Equal(agent.ID, list.Agents[0].ID)
	})
}

func (s *v2APISuite) TestAgentCreate() {
	s.Run("Returns error if ID is included in request", func() {
		payload := sampleAgentPayload()
		payload["id"] = ulid.Make().String()
		rec := s.Request(http.MethodPost, "/v2/agents", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field id: this field cannot be written by the user")
	})

	s.Run("Returns error if usage_id is included in request", func() {
		payload := sampleAgentPayload()
		payload["usage_id"] = ulid.Make().String()
		rec := s.Request(http.MethodPost, "/v2/agents", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field usage_id: this field cannot be written by the user")
	})

	s.Run("Returns error if name is missing", func() {
		payload := sampleAgentPayload()
		delete(payload, "name")
		rec := s.Request(http.MethodPost, "/v2/agents", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "missing name: this field is required")
	})

	s.Run("Returns error if slug is invalid", func() {
		payload := sampleAgentPayload()
		payload["slug"] = "invalid/slug"
		rec := s.Request(http.MethodPost, "/v2/agents", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "invalid field slug: slug contains invalid characters")
	})

	s.Run("Returns error if description is missing", func() {
		payload := sampleAgentPayload()
		delete(payload, "description")
		rec := s.Request(http.MethodPost, "/v2/agents", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "missing description: this field is required")
	})

	s.Run("Returns error if the JSON is invalid", func() {
		rec := s.RequestRaw(http.MethodPost, "/v2/agents", "application/json", []byte(`{not json`), true)
		s.AssertAPIError(rec, http.StatusBadRequest, "could not parse agent data")
	})

	s.Run("Successfully creates a new agent", func() {
		payload := sampleAgentPayload()
		rec := s.Request(http.MethodPost, "/v2/agents", payload)
		s.Equal(http.StatusCreated, rec.Code)
		var agent api.Agent
		s.DecodeJSON(rec, &agent)
		s.False(agent.ID.IsZero())
		s.NotEmpty(agent.Slug)
		s.False(agent.Created.IsZero())
		s.False(agent.Modified.IsZero())
	})
}

func (s *v2APISuite) TestAgentRetrieve() {
	s.Run("Returns error if ULID is malformed", func() {
		rec := s.Request(http.MethodGet, "/v2/agents/not-a-ulid", nil)
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
	})

	s.Run("Returns error if agent does not exist", func() {
		rec := s.Request(http.MethodGet, "/v2/agents/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "agent not found")
	})

	s.Run("Retrieves an agent without any errors", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodGet, "/v2/agents/"+agent.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var out api.Agent
		s.DecodeJSON(rec, &out)
		s.Equal(agent, out)
	})
}

func (s *v2APISuite) TestAgentUpdate() {
	s.Run("Returns error if ULID is malformed", func() {
		rec := s.Request(http.MethodPut, "/v2/agents/not-a-ulid", map[string]any{"name": "Invalid ID"})
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
	})

	s.Run("Returns error if agent does not exist", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/agents/"+missing.String(),
			agentUpdatePayload(missing, "Casper", "The friendly ghost"))
		s.AssertAPIError(rec, http.StatusNotFound, "agent not found")
	})

	s.Run("Returns error if ID is missing", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodPut, "/v2/agents/"+agent.ID.String(), map[string]any{
			"name":        "Incorrect ID",
			"description": "Test description",
		})
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id required for this operation")
	})

	s.Run("Returns error if IDs do not match", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodPut, "/v2/agents/"+agent.ID.String(),
			agentUpdatePayload(ulid.Make(), "Mismatched ID", "Test description"))
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id does not match request id")
	})

	s.Run("Returns error if name is missing", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodPut, "/v2/agents/"+agent.ID.String(), map[string]any{
			"id":          agent.ID.String(),
			"description": agent.Description,
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity,
			"missing name: this field is required")
	})

	s.Run("Returns error if description is missing", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodPut, "/v2/agents/"+agent.ID.String(), map[string]any{
			"id":   agent.ID.String(),
			"name": agent.Name,
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity,
			"missing description: this field is required")
	})

	s.Run("Returns error if the JSON is invalid", func() {
		s.Run("Update", func() {
			agent := s.createAgentViaAPI()
			rec := s.RequestRaw(http.MethodPut, "/v2/agents/"+agent.ID.String(), "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse agent data")
		})
	})

	s.Run("Successfully updates agent", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodPut, "/v2/agents/"+agent.ID.String(),
			agentUpdatePayload(agent.ID, "Updated Agent", "Updated description"))
		s.Equal(http.StatusOK, rec.Code)
		var updated api.Agent
		s.DecodeJSON(rec, &updated)
		s.Equal(agent.ID, updated.ID)
		s.Equal("Updated Agent", updated.Name)
		s.Equal("Updated description", updated.Description)
	})
}

func (s *v2APISuite) TestAgentDelete() {
	s.Run("Returns error if ULID is malformed", func() {
		rec := s.Request(http.MethodDelete, "/v2/agents/not-a-ulid", nil)
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
	})

	s.Run("Returns error if agent cannot be deleted", func() {
		s.useMock(func(b *mock.Store) {
			b.OnDeleteAgent = func(sql.NamedArg) (sql.Result, error) {
				return nil, errors.TidalErrDeleteRestricted
			}
		})
		rec := s.Request(http.MethodDelete, "/v2/agents/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusConflict, "agent cannot be deleted because other records depend on it")
	})

	s.Run("Successfully deletes an agent", func() {
		agent := s.createAgentViaAPI()
		rec := s.Request(http.MethodDelete, "/v2/agents/"+agent.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/agents/"+agent.ID.String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "agent not found")
	})
}
