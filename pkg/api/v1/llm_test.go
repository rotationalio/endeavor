package api

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateModel(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		req := &LLM{
			Name:        "Valid Model",
			Description: "This is a valid model description.",
			Provider:    "Example Provider",
			Endpoint:    "https://api.example.com/model",
			Slug:        "author/model",
		}
		require.NoError(t, req.Validate(true), "expected valid model to pass validation")
	})

	t.Run("MissingProvider", func(t *testing.T) {
		req := &LLM{
			Name:        "Invalid Model",
			Description: "This model has an invalid endpoint.",
		}
		err := req.Validate(true)
		require.Error(t, err, "expected model with missing provider to fail validation")
	})
}
