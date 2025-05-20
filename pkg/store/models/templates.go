package models

import (
	"github.com/rotationalio/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

// TaskTemplate is a predefined template for common AI tasks.
type TaskTemplate struct {
	BaseModel
	Name        string         // Name of the task
	Description string         // Description of the task
	Type        enum.TaskType  // Type of task (e.g. translation, summarization)
	Prompt      PromptTemplate // The prompt template associated with this task
	Parameters  map[string]any // Suggested parameters for the task
	Metrics     []*Metric      // List of metrics for evaluating the task
}

// PromptTemplate is a validated template for rendering prompts.
type PromptTemplate struct {
	BaseModel
	Messages       []*MessageTemplate // The messages in the prompt template
	TaskTemplateID ulid.ULID          // The ID of the task template this prompt belongs to
}

// MessageTemplate defines a single message in a conversation-style prompt, templated
// to support different sets of input variables.
type MessageTemplate struct {
	BaseModel
	Role             enum.RoleType       // The role of the message (e.g. user, assistant)
	Content          string              // The templated content of the message
	Type             enum.TemplateFormat // The format of the message (e.g. f-string, jinja, go)
	PromptTemplateID ulid.ULID           // The ID of the prompt template this message belongs to
}
