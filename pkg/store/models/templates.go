package models

import (
	"database/sql"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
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
	TaskID      ulid.ULID          // The ID of the task this prompt belongs to
	task        *Task              // The task this prompt belongs to
	messages    []*MessageTemplate // The messages in the prompt template
	numMessages int                // Number of messages in the prompt template
}

func (p *PromptTemplate) Scan(scanner Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.TaskID,
		&p.Created,
		&p.Modified,
	)
}

func (p *PromptTemplate) ScanWithCount(scanner Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.TaskID,
		&p.Created,
		&p.Modified,
		&p.numMessages,
	)
}

func (p *PromptTemplate) Params() []any {
	return []any{
		sql.Named("id", p.ID),
		sql.Named("task_id", p.TaskID),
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

func (p *PromptTemplate) SetMessages(messages []*MessageTemplate) {
	p.messages = messages
	p.numMessages = len(messages)
}

func (p *PromptTemplate) Messages() ([]*MessageTemplate, error) {
	if p.messages == nil {
		return nil, errors.ErrMissingAssociation
	}
	return p.messages, nil
}

func (p *PromptTemplate) NumMessages() int {
	if len(p.messages) > 0 {
		return len(p.messages)
	}
	return p.numMessages
}

// MessageTemplate defines a single message in a conversation-style prompt, templated
// to support different sets of input variables.
type MessageTemplate struct {
	BaseModel
	PromptTemplateID ulid.ULID           // The ID of the prompt template this message belongs to
	Index            int                 // The index of the message in the prompt template
	Role             enum.RoleType       // The role of the message (e.g. user, assistant)
	Content          string              // The templated content of the message
	Type             enum.TemplateFormat // The format of the message (e.g. f-string, jinja, go)
	prompt_template  *PromptTemplate     // The prompt template this message belongs to
}

func (m *MessageTemplate) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.PromptTemplateID,
		&m.Index,
		&m.Role,
		&m.Content,
		&m.Type,
		&m.Created,
		&m.Modified,
	)
}

func (m *MessageTemplate) Params() []any {
	return []any{
		sql.Named("id", m.ID),
		sql.Named("prompt_template_id", m.PromptTemplateID),
		sql.Named("idx", m.Index),
		sql.Named("role", m.Role),
		sql.Named("content", m.Content),
		sql.Named("type", m.Type),
		sql.Named("created", m.Created),
		sql.Named("modified", m.Modified),
	}
}

func (m *MessageTemplate) SetPromptTemplate(prompt *PromptTemplate) {
	m.prompt_template = prompt
	m.PromptTemplateID = prompt.ID
}

func (m *MessageTemplate) PromptTemplate() (*PromptTemplate, error) {
	if m.prompt_template == nil {
		return nil, errors.ErrMissingAssociation
	}
	return m.prompt_template, nil
}
