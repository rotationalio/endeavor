package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
)

// TaskTemplate is a predefined template for common AI tasks.
type TaskTemplate struct {
	BaseModel
	Name            string          `json:"name"`             // Name of the task
	Description     string          `json:"description"`      // Description of the task
	Type            enum.TaskType   `json:"type"`             // Type of task (e.g. translation, summarization)
	Prompts         Prompts         `json:"prompts"`          // Prompts for the task
	Metrics         Criteria        `json:"metrics"`          // List of metrics for evaluating the task
	ModelParameters ModelParameters `json:"model_parameters"` // Suggested parameters for the task
}
