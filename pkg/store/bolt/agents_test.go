package bolt_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *boltTestSuite) TestListAgents() {
	// Create some agents in the store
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
		err := s.store.CreateAgent(context.Background(), agent)
		s.NoError(err, "should create agent without error")
	}
	defer s.resetStore()

	s.T().Run("ListAgents", func(t *testing.T) {
		// List all the agents in the store
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 10)
		result, err := s.store.ListAgents(context.Background(), cursor)
		require.NoError(t, err, "should list agents without error")
		require.Len(t, result.Agents, len(agents), "should return correct number of agents")
	})

	s.T().Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the agents bucket does not exist
	})

	s.T().Run("MultiplePages", func(t *testing.T) {
		// Test listing agents across multiple pages
	})
}

func TestCreateAgent(t *testing.T) {
	t.Run("CreateAgent", func(t *testing.T) {
		// Test creating a new agent in the store
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the agents bucket does not exist
	})
}

func TestGetAgent(t *testing.T) {
	t.Run("GetAgent", func(t *testing.T) {
		// Test retrieving an agent by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the agent does not exist
	})
}

func TestUpdateAgent(t *testing.T) {
	t.Run("UpdateAgent", func(t *testing.T) {
		// Test updating an existing agent
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the agent does not exist
	})
}

func TestDeleteAgent(t *testing.T) {
	t.Run("DeleteAgent", func(t *testing.T) {
		// Test deleting an agent by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the agent does not exist
	})
}
