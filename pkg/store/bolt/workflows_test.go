package bolt_test

import "testing"

func TestCreateWorkflow(t *testing.T) {
	t.Run("CreateWorkflow", func(t *testing.T) {
		// Test creating a new workflow in the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the workflows bucket does not exist
	})
}

func TestGetWorkflow(t *testing.T) {
	t.Run("GetWorkflow", func(t *testing.T) {
		// Test retrieving a workflow by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the workflow does not exist
	})
}

func TestListWorkflows(t *testing.T) {
	t.Run("ListWorkflows", func(t *testing.T) {
		// Test listing workflows for an agent
	})

	t.Run("NoWorkflows", func(t *testing.T) {
		// Test that an empty list is returned if no workflows exist for the agent
	})
}

func TestUpdateWorkflow(t *testing.T) {
	t.Run("UpdateWorkflow", func(t *testing.T) {
		// Test updating an existing workflow
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the workflow does not exist
	})
}

func TestDeleteWorkflow(t *testing.T) {
	t.Run("DeleteWorkflow", func(t *testing.T) {
		// Test deleting a workflow by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the workflow does not exist
	})
}
