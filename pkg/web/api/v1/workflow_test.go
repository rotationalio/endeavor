package api_test

import "testing"

func TestValidateWorkflow(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		// Should pass validation for a valid workflow
	})

	t.Run("MissingName", func(t *testing.T) {
		// Should return an error if the name is missing
	})
}
