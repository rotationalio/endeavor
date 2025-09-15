package models

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/templates"
	"go.rtnl.ai/ulid"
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

// Prompt represents a prompt template that can be rendered for an LLM.
type Prompt struct {
	Index    uint                `json:"index"`    // The order of the prompt in a prompt sequence
	Role     enum.RoleType       `json:"role"`     // The role associated with the prompt (e.g. user, assistant)
	Template string              `json:"template"` // The template to render
	Renderer enum.TemplateFormat `json:"renderer"` // How the template should be rendered (e.g. f-string, jinja, go)
}

func (m *Prompt) Render(context map[string]any) (message *ChatMessage, err error) {
	message = &ChatMessage{
		Role: m.Role,
	}

	var tmpl templates.Formatter
	if tmpl, err = templates.New(m.Renderer); err != nil {
		return nil, err
	}

	if message.Content, err = tmpl.Render(m.Template, context); err != nil {
		return nil, err
	}

	return message, nil
}

type Prompts []*Prompt

// Render the prompts using the provided data into OpenAI chat messages format.
func (p Prompts) Render(context *InputContext) (messages MessagePrompt, err error) {
	var values map[string]any
	if values, err = context.Context(); err != nil {
		return nil, err
	}

	messages = make(MessagePrompt, 0, len(p))
	for _, msg := range p {
		// TODO: Return validation errors
		var rendered *ChatMessage
		if rendered, err = msg.Render(values); err != nil {
			return nil, err
		}
		messages = append(messages, rendered)
	}
	return messages, nil
}

const DefaultContextKey = "context"

// InputContext contains a typed context value to be rendered into prompts.
type InputContext struct {
	Value any           `json:"value"` // The context values to be filled into the prompt
	Mime  enum.MimeType `json:"mime"`  // The MIME type of the context value (e.g. text/plain, application/json)
}

// Return the context as a map[string]any for rendering into templates.
func (c *InputContext) Context() (context map[string]any, err error) {
	switch c.Mime {
	case enum.MimeTypeTextPlain:
		context = map[string]any{
			DefaultContextKey: c.Value,
		}
	case enum.MimeTypeApplicationJSON:
		switch v := c.Value.(type) {
		case map[string]any:
			context = v
		case string:
			if err = json.Unmarshal([]byte(v), &context); err != nil {
				return nil, err
			}
		default:
			return nil, errors.New("invalid JSON context format")
		}
	default:
		return nil, errors.New("unsupported context MIME type")
	}
	return context, nil
}

type RAGContext struct {
	ID    ulid.ULID `json:"id"` // ID for retrieval
	value any       // Cached value
}

func (r *RAGContext) SetValue(value any) {
	r.value = value
}

func (r *RAGContext) Value() any {
	return r.value
}

// Parse the input context from a string, which can be JSON objects, a map of key-value
// pairs, or even template code.
func ParseTemplateContext(s string) (context *InputContext) {
	context = &InputContext{}

	// Try to parse as a map[string]any
	if err := json.Unmarshal([]byte(s), &context.Value); err == nil {
		context.Mime = enum.MimeTypeApplicationJSON
		return context
	}

	// Otherwise, treat this as a single context value
	context.Value = s
	context.Mime = enum.MimeTypeTextPlain
	return context
}

// Marshal the TemplateContext as a human-readable string.
func (c *InputContext) String() (_ string, err error) {
	var data []byte

	// TODO: Handle other MIME types
	switch c.Mime {
	case enum.MimeTypeApplicationJSON:
		if data, err = json.MarshalIndent(c.Value, "", "  "); err != nil {
			return "", err
		}
	}

	return string(data), nil
}
