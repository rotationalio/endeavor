package api_test

import "testing"

func TestValidateTask(t *testing.T) {
	t.Run("ValidCreate", func(t *testing.T) {
		// Test creating a task with metrics and test cases

		// Test creating a task with only metrics
	})

	t.Run("NoIDOnCreate", func(t *testing.T) {
		// Test creating a task with an ID fails validation
	})

	t.Run("MissingMetrics", func(t *testing.T) {
		// A new task must have at least one metric
	})

	t.Run("InvalidMetric", func(t *testing.T) {
		// A task with an invalid metric should fail validation
	})

	t.Run("InvalidTestCase", func(t *testing.T) {
		// A task with an invalid test case should fail validation
	})

	t.Run("MissingName", func(t *testing.T) {
		// A task must have a name
	})

	t.Run("MissingDescription", func(t *testing.T) {
		// A task must have a description
	})

	t.Run("MissingState", func(t *testing.T) {
		// A task must have a state
	})

	t.Run("InvalidState", func(t *testing.T) {
		// A task with an invalid state should fail validation
	})
}
