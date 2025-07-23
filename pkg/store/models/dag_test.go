package models_test

import (
	"testing"
)

func TestDAG(t *testing.T) {
	t.Run("CreateDAG", func(t *testing.T) {
		// Test creating a DAG from scratch with the helper commands
	})

	t.Run("Iter", func(t *testing.T) {
		// Should be able to iterate over linear DAGs
	})

	t.Run("GetStatus", func(t *testing.T) {
		// Status should return the status of the final node in the DAG
	})
}
