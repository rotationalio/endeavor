package api_test

import (
	"testing"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/stretchr/testify/require"
)

func TestValidatePromptTemplate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		req := &api.PromptTemplate{
			Name: "Valid Template",
			Messages: []*api.MessageTemplate{
				{
					Role:    "system",
					Content: "You are a helpful assistant.",
					Type:    enum.TemplateFormatFString.String(),
				},
				{
					Role:    "user",
					Content: "What is the weather like today?",
					Type:    enum.TemplateFormatFString.String(),
				},
			},
		}
		require.NoError(t, req.Validate(true), "expected valid prompt template to pass validation")
	})

	t.Run("MissingName", func(t *testing.T) {
		req := &api.PromptTemplate{
			Messages: []*api.MessageTemplate{
				{
					Role:    "user",
					Content: "What is the capital of France?",
					Type:    enum.TemplateFormatFString.String(),
				},
			},
		}
		err := req.Validate(true)
		require.Error(t, err, "expected prompt template with missing name to fail validation")
	})

	t.Run("InvalidTemplate", func(t *testing.T) {
		req := &api.PromptTemplate{
			Name: "Invalid Template",
			Messages: []*api.MessageTemplate{
				{
					Role: "user",
					Type: enum.TemplateFormatGo.String(),
				},
			},
		}
		err := req.Validate(true)
		require.Error(t, err, "expected prompt template with invalid message to fail validation")
	})
}
