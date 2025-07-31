package bolt_test

import "testing"

func TestListRuns(t *testing.T) {
	t.Run("ListRuns", func(t *testing.T) {
		// Test listing runs from the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the runs bucket does not exist
	})

	t.Run("MultiplePages", func(t *testing.T) {
		// Test listing runs across multiple pages
	})
}

func TestCreateRun(t *testing.T) {
	t.Run("CreateRun", func(t *testing.T) {
		// Test creating a new run in the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the runs bucket does not exist
	})
}

func TestGetRun(t *testing.T) {
	t.Run("GetRun", func(t *testing.T) {
		// Test retrieving a run by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the run does not exist
	})
}

func TestUpdateRun(t *testing.T) {
	t.Run("UpdateRun", func(t *testing.T) {
		// Test updating an existing run
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the run does not exist
	})
}

func TestDeleteRun(t *testing.T) {
	t.Run("DeleteRun", func(t *testing.T) {
		// Test deleting a run by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the run does not exist
	})
}
