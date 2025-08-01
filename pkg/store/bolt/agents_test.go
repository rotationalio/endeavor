package bolt_test

import "testing"

func TestListAgents(t *testing.T) {
	t.Run("ListAgents", func(t *testing.T) {
		// Test listing agents from the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the agents bucket does not exist
	})

	t.Run("MultiplePages", func(t *testing.T) {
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
