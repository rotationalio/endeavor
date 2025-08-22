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
				Renderer: enum.TemplateFormatFString.String(),
			},
			{
				Role:     "user",
				Template: "What is the weather like today?",
				Renderer: enum.TemplateFormatFString.String(),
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

func TestValidateTaskTemplate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		req := &api.TaskTemplate{
			Name:        "Valid Task Template",
			Description: "A template for testing task validation.",
			Type:        enum.TaskSummarization,
			Prompts: api.Prompts{
				{
					Role:     "system",
					Template: "You are a summarization assistant.",
					Renderer: enum.TemplateFormatFString.String(),
				},
				{
					Role:     "user",
					Template: "Please summarize the following text: {{.text}}",
					Renderer: enum.TemplateFormatGo.String(),
				},
			},
			Metrics: []*api.Metric{
				{
					Name:        "coherence",
					Description: "Measures how coherent the summary is.",
					Type:        enum.MetricTypeNumeric.String(),
				},
			},
			ModelParameters: map[string]any{
				"temperature": 0.5,
				"max_tokens":  150,
			},
		}
		require.NoError(t, req.Validate(true), "expected valid task template to pass validation")
	})

	t.Run("MissingName", func(t *testing.T) {
		req := &api.TaskTemplate{
			Description: "A template without a name.",
			Type:        enum.TaskSummarization,
			Prompts: api.Prompts{
				{
					Role:     "user",
					Template: "What is the capital of France?",
					Renderer: enum.TemplateFormatFString.String(),
				},
			},
			Metrics: []*api.Metric{
				{
					Name:        "accuracy",
					Description: "Measures the accuracy of the task.",
					Type:        enum.MetricTypeNumeric.String(),
				},
			},
		}
		err := req.Validate(true)
		require.Error(t, err, "expected task template with missing name to fail validation")
	})

	t.Run("InvalidMessage", func(t *testing.T) {
		req := &api.TaskTemplate{
			Name:        "Invalid Task Template",
			Description: "A template with an invalid message.",
			Type:        enum.TaskSummarization,
		}
		err := req.Validate(true)
		require.Error(t, err, "expected task template with missing messages to fail validation")

		req.Prompts = api.Prompts{
			{
				Role:     "user",
				Renderer: enum.TemplateFormatGo.String(),
			},
		}
		err = req.Validate(true)
		require.Error(t, err, "expected task template with invalid message to fail validation")
	})

	t.Run("InvalidMetric", func(t *testing.T) {
		req := &api.TaskTemplate{
			Name:        "Invalid Metric Task Template",
			Description: "A template with an invalid metric.",
			Type:        enum.TaskSummarization,
			Prompts: api.Prompts{
				{
					Role:     "system",
					Template: "You are a summarization assistant.",
					Renderer: enum.TemplateFormatFString.String(),
				},
			},
		}
		err := req.Validate(true)
		require.Error(t, err, "expected task template with missing metrics to fail validation")
		req.Metrics = []*api.Metric{
			{
				Name: "coherence",
				Type: enum.MetricTypeNumeric.String(),
			},
		}
		err = req.Validate(true)
		require.Error(t, err, "expected task template with missing metric description to fail validation")
	})
}
