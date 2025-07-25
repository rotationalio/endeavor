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
	Name     string              `json:"name"`     // Name of the prompt template
	TaskID   ulid.ULID           `json:"task_id"`  // The ID of the task this prompt belongs to
	Messages MessageTemplateList `json:"messages"` // List of messages in the prompt template
	task     *Task               // The task this prompt belongs to
}

func (p *PromptTemplate) Scan(scanner Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.TaskID,
		&p.Name,
		&p.Messages,
		&p.Created,
		&p.Modified,
	)
}

func (p *PromptTemplate) Params() []any {
	return []any{
		sql.Named("id", p.ID),
		sql.Named("task_id", p.TaskID),
		sql.Named("name", p.Name),
		sql.Named("messages", p.Messages),
		sql.Named("created", p.Created),
		sql.Named("modified", p.Modified),
	}
}

func (p *PromptTemplate) SetTask(task *Task) {
	p.task = task
	p.TaskID = task.ID
}

func (p *PromptTemplate) Task() (*Task, error) {
	if p.task == nil {
		return nil, errors.ErrMissingAssociation
	}
	return p.task, nil
}

func (p *PromptTemplate) Render(data TemplateArgs) (messages MessagePrompt, err error) {
	return p.Messages.Render(data)
}

// MessageTemplate defines a single message in a conversation-style prompt, templated
// to support different sets of input variables.
type MessageTemplate struct {
	Role    enum.RoleType       `json:"role"`    // The role of the message (e.g. user, assistant)
	Content string              `json:"content"` // The templated content of the message
	Type    enum.TemplateFormat `json:"type"`    // The format of the message (e.g. f-string, jinja, go)
}

func (m *MessageTemplate) Render(data TemplateArgs) (message *ChatMessage, err error) {
	message = &ChatMessage{
		Role: m.Role,
	}

	var tmpl templates.Formatter
	if tmpl, err = templates.New(m.Type); err != nil {
		return nil, err
	}

	if message.Content, err = tmpl.Render(m.Content, data.Any()); err != nil {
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
func (m MessageTemplateList) Render(data TemplateArgs) (messages MessagePrompt, err error) {
	messages = make(MessagePrompt, 0, len(m))
	for _, msg := range m {
		var rendered *ChatMessage
		if rendered, err = msg.Render(data); err != nil {
			return nil, err
		}
		messages = append(messages, rendered)
	}
	return messages, nil
}
