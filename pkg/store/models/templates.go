package models

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"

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
	TaskID   ulid.ULID           // The ID of the task this prompt belongs to
	Messages MessageTemplateList // List of messages in the prompt template
	task     *Task               // The task this prompt belongs to
}

func (p *PromptTemplate) Scan(scanner Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.TaskID,
		&p.Messages,
		&p.Created,
		&p.Modified,
	)
}

func (p *PromptTemplate) Params() []any {
	return []any{
		sql.Named("id", p.ID),
		sql.Named("task_id", p.TaskID),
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

// MessageTemplate defines a single message in a conversation-style prompt, templated
// to support different sets of input variables.
type MessageTemplate struct {
	BaseModel
	Role    enum.RoleType       `json:"role"`    // The role of the message (e.g. user, assistant)
	Content string              `json:"content"` // The templated content of the message
	Type    enum.TemplateFormat `json:"type"`    // The format of the message (e.g. f-string, jinja, go)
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
