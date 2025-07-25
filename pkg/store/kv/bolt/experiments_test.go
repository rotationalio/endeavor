package bolt_test

import "testing"

func TestCreateExperiment(t *testing.T) {
	t.Run("CreateExperiment", func(t *testing.T) {
		// Test creating a new experiment in the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the experiments bucket does not exist
	})
}

func TestGetExperiment(t *testing.T) {
	t.Run("GetExperiment", func(t *testing.T) {
		// Test retrieving an experiment by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the experiment does not exist
	})
}

func TestListExperiments(t *testing.T) {
	t.Run("ListExperiments", func(t *testing.T) {
		// Test listing all experiments in the store
	})

	t.Run("BucketNotFound", func(t *testing.T) {
		// Test that an error is returned if the experiments bucket does not exist
	})

	t.Run("MultiplePages", func(t *testing.T) {
		// Test experiments on multiple pages
	})
}

func TestUpdateExperiment(t *testing.T) {
	t.Run("UpdateExperiment", func(t *testing.T) {
		// Test updating an existing experiment
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the experiment does not exist
	})
}

func TestDeleteExperiment(t *testing.T) {
	t.Run("DeleteExperiment", func(t *testing.T) {
		// Test deleting an experiment by ID
	})

	t.Run("NotFound", func(t *testing.T) {
		// Test that an error is returned if the experiment does not exist
	})
}
