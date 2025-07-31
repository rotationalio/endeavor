package models

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/templates"
	"go.rtnl.ai/ulid"
)

// TaskTemplate is a predefined template for common AI tasks.
type TaskTemplate struct {
	BaseModel
	Name            string              `json:"name"`             // Name of the task
	Description     string              `json:"description"`      // Description of the task
	Type            enum.TaskType       `json:"type"`             // Type of task (e.g. translation, summarization)
	Messages        MessageTemplateList `json:"messages"`         // Prompt template as a list of messages
	Metrics         Criteria            `json:"metrics"`          // List of metrics for evaluating the task
	ModelParameters ModelParameters     `json:"model_parameters"` // Suggested parameters for the task
}

func (t *TaskTemplate) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.Name,
		&t.Description,
		&t.Type,
		&t.Messages,
		&t.Metrics,
		&t.ModelParameters,
		&t.Created,
		&t.Modified,
	)
}

func (t *TaskTemplate) Params() []any {
	return []any{
		sql.Named("id", t.ID),
		sql.Named("name", t.Name),
		sql.Named("description", t.Description),
		sql.Named("type", t.Type),
		sql.Named("messages", t.Messages),
		sql.Named("metrics", t.Metrics),
		sql.Named("model_parameters", t.ModelParameters),
		sql.Named("created", t.Created),
		sql.Named("modified", t.Modified),
	}
}

// PromptTemplate is a validated template for rendering prompts.
type PromptTemplate struct {
	BaseModel
	Name         string              `json:"name"`          // Name of the prompt template
	ExperimentID ulid.ULID           `json:"experiment_id"` // The ID of the task this prompt belongs to
	Messages     MessageTemplateList `json:"messages"`      // List of messages in the prompt template
}

func (p *PromptTemplate) Scan(scanner Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.ExperimentID,
		&p.Name,
		&p.Messages,
		&p.Created,
		&p.Modified,
	)
}

func (p *PromptTemplate) Params() []any {
	return []any{
		sql.Named("id", p.ID),
		sql.Named("task_id", p.ExperimentID),
		sql.Named("name", p.Name),
		sql.Named("messages", p.Messages),
		sql.Named("created", p.Created),
		sql.Named("modified", p.Modified),
	}
}

func (p *PromptTemplate) Render(context *TemplateContext) (messages MessagePrompt, err error) {
	return p.Messages.Render(context)
}

// MessageTemplate defines a single message in a conversation-style prompt, templated
// to support different sets of input variables.
type MessageTemplate struct {
	Role    enum.RoleType       `json:"role"`    // The role of the message (e.g. user, assistant)
	Content string              `json:"content"` // The templated content of the message
	Type    enum.TemplateFormat `json:"type"`    // The format of the message (e.g. f-string, jinja, go)
}

func (m *MessageTemplate) Render(context map[string]any) (message *ChatMessage, err error) {
	message = &ChatMessage{
		Role: m.Role,
	}

	var tmpl templates.Formatter
	if tmpl, err = templates.New(m.Type); err != nil {
		return nil, err
	}

	if message.Content, err = tmpl.Render(m.Content, context); err != nil {
		return nil, err
	}

	return message, nil
}

type MessageTemplateList []*MessageTemplate

func (m *MessageTemplateList) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), m)
	case []byte:
		return json.Unmarshal(v, m)
	}

	return fmt.Errorf("cannot scan %T into MessageTemplateList", src)
}

func (m MessageTemplateList) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// Render the messages using the provided data into OpenAI chat messages format.
func (m MessageTemplateList) Render(context *TemplateContext) (messages MessagePrompt, err error) {
	messages = make(MessagePrompt, 0, len(m))
	for _, msg := range m {
		var rendered *ChatMessage

		// TODO: Render RAG context if available
		switch msg.Role {
		case enum.RoleTypeSystem:
			if rendered, err = msg.Render(context.System); err != nil {
				return nil, err
			}
		case enum.RoleTypeUser:
			if rendered, err = msg.Render(context.User); err != nil {
				return nil, err
			}
		default:
			// No context is provided for assistant or other roles
			if rendered, err = msg.Render(map[string]any{}); err != nil {
				return nil, err
			}
		}
		messages = append(messages, rendered)
	}
	return messages, nil
}

const DefaultContextKey = "context"

// TemplateContext represents values that can be used to render prompt templates.
type TemplateContext struct {
	System map[string]any         `json:"system,omitempty"` // System context for the prompt
	User   map[string]any         `json:"user"`             // User context for the prompt
	RAG    map[string]*RAGContext `json:"rag,omitempty"`    // RAG context for the prompt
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
func ParseTemplateContext(s string) (context *TemplateContext) {
	context = &TemplateContext{}

	// Try to parse as a map[string]any
	if err := json.Unmarshal([]byte(s), &context.User); err == nil {
		return context
	}

	// Otherwise, treat this as a single context value
	context.User = map[string]any{
		DefaultContextKey: s,
	}
	return context
}

// Marshal the TemplateContext as a human-readable string.
func (c *TemplateContext) String() (_ string, err error) {
	var data []byte
	if len(c.User) == 1 {
		if value, ok := c.User[DefaultContextKey]; ok {
			// Attempt to marshal the value as JSON
			if data, err = json.MarshalIndent(value, "", "  "); err == nil {
				return string(data), nil
			}

			// Otherwise, assume this value is a non-JSON string
			var str string
			if str, ok = value.(string); ok {
				return str, nil
			}

			return "", errors.ErrContextNotRenderable
		}
	}

	// Otherwise, marshal the context to JSON
	if data, err = json.MarshalIndent(c.User, "", "  "); err != nil {
		return "", err
	}

	return string(data), nil
}
