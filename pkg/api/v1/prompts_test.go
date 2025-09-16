package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestValidatePromptTemplate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		req := &api.Prompts{
			{
				Role:     "system",
				Template: "You are a helpful assistant.",
				Renderer: enum.TemplateFormatSprintf.String(),
			},
			{
				Role:     "user",
				Template: "What is the weather like today?",
				Renderer: enum.TemplateFormatSprintf.String(),
			},
		}
		require.NoError(t, req.Validate(true), "expected valid prompt template to pass validation")
	})

	t.Run("InvalidTemplate", func(t *testing.T) {
		req := &api.Prompts{
			{
				Role:     "user",
				Renderer: enum.TemplateFormatGo.String(),
			},
		}
		err := req.Validate(true)
		require.Error(t, err, "expected prompt template with invalid message to fail validation")
	})
}
