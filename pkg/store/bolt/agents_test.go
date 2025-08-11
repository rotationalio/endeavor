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
		cursor := models.NewULIDCursor(ulid.Null, ulid.Null, 1)
		result, err := s.store.ListAgents(context.Background(), cursor)
		require.NoError(t, err, "should list agents without error")
		require.Len(t, result.Agents, 1, "should return one agent per page")
		require.Equal(t, agents[0].ID, result.Agents[0].ID, "should return the first agent on the first page")
		require.NotEmpty(t, result.Page.NextPage, "should have a next page cursor")

		// Fetch the next page
		cursor = result.Page.NextPage
		result, err = s.store.ListAgents(context.Background(), cursor)
		require.NoError(t, err, "should list page 2 without error")
		require.Len(t, result.Agents, 1, "should return one agent on the second page")
		require.Equal(t, agents[1].ID, result.Agents[0].ID, "should return the second agent on the second page")
		require.Empty(t, result.Page.NextPage, "should not have a next page cursor on the last page")

		// Fetch the previous page
		cursor = result.Page.PrevPage
		result, err = s.store.ListAgents(context.Background(), cursor)
		require.NoError(t, err, "should list previous page without error")
		require.Len(t, result.Agents, 1, "should return one agent on the previous page")
		require.Equal(t, agents[0].ID, result.Agents[0].ID, "should return the first agent on the previous page")
		require.NotEmpty(t, result.Page.NextPage, "should have a next page cursor")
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
