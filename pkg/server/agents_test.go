package server_test

import (
	"context"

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

	s.Run("NoAgents", func() {
		// Should return an empty list if no agents exist
	})

	s.Run("MultipleAgents", func() {
		// Should return a list of agents
		result, err := s.client.ListAgents(context.Background(), &api.AgentListQuery{})
		s.NoError(err, "should list agents without error")
		s.Len(result.Agents, len(agents), "should return correct number of agents")
	})

	s.Run("Pagination", func() {
		// Should paginate results
	})
}

func (s *serverTestSuite) TestCreateAgent() {
	s.Run("Success", func() {
		// Should create a new agent successfully
	})

	s.Run("MissingName", func() {
		// Should return an error if the name is missing
	})
}

func (s *serverTestSuite) TestGetAgent() {
	s.Run("Success", func() {
		// Should return the agent details for a valid ID
	})

	s.Run("NotFound", func() {
		// Should return an error if the agent does not exist
	})
}

func (s *serverTestSuite) TestUpdateAgent() {
	s.Run("Success", func() {
		// Should update the agent details successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the agent does not exist
	})

	s.Run("InvalidUpdate", func() {
		// Should return error if a field is not updatable
	})
}

func (s *serverTestSuite) TestDeleteAgent() {
	s.Run("Success", func() {
		// Should delete the agent successfully
	})

	s.Run("NotFound", func() {
		// Should return an error if the agent does not exist
	})
}
