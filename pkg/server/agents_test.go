package server_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *serverTestSuite) TestListAgents() {
	mock := s.getMockStore()
	agents := []*models.Agent{
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Athena",
			Description: "Information Retrieval",
		},
		{
			BaseModel: models.BaseModel{
				ID: ulid.Make(),
			},
			Name:        "Apollo",
			Description: "Task Management",
		},
	}

	for _, agent := range agents {
		mock.SetAgentFixture(agent)
	}

	s.T().Run("NoAgents", func(t *testing.T) {
		// Should return an empty list if no agents exist
	})

	s.T().Run("MultipleAgents", func(t *testing.T) {
		// Should return a list of agents
		result, err := s.client.ListAgents(context.Background(), &api.AgentListQuery{})
		require.NoError(t, err, "should list agents without error")
		require.Len(t, result.Agents, len(agents), "should return correct number of agents")
	})

	s.T().Run("Pagination", func(t *testing.T) {
		// Should paginate results
	})
}

func (s *serverTestSuite) TestCreateAgent() {
	s.T().Run("Success", func(t *testing.T) {
		// Should create a new agent successfully
	})

	s.T().Run("MissingName", func(t *testing.T) {
		// Should return an error if the name is missing
	})
}

func (s *serverTestSuite) TestGetAgent() {
	s.T().Run("Success", func(t *testing.T) {
		// Should return the agent details for a valid ID
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error if the agent does not exist
	})
}

func (s *serverTestSuite) TestUpdateAgent() {
	s.T().Run("Success", func(t *testing.T) {
		// Should update the agent details successfully
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error if the agent does not exist
	})

	s.T().Run("InvalidUpdate", func(t *testing.T) {
		// Should return error if a field is not updatable
	})
}

func (s *serverTestSuite) TestDeleteAgent() {
	s.T().Run("Success", func(t *testing.T) {
		// Should delete the agent successfully
	})

	s.T().Run("NotFound", func(t *testing.T) {
		// Should return an error if the agent does not exist
	})
}
