package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/templates"
	"go.rtnl.ai/ulid"
)

type TaskTemplate struct {
	ID              ulid.ULID          `json:"id,omitempty"`
	Name            string             `json:"name"`
	Description     string             `json:"description"`
	Type            enum.TaskType      `json:"type"`
	Messages        []*MessageTemplate `json:"messages"`
	Metrics         []*Metric          `json:"metrics"`
	ModelParameters map[string]any     `json:"model_parameters,omitempty"`
	Created         time.Time          `json:"created,omitempty"`
	Modified        time.Time          `json:"modified,omitempty"`
}

type TaskTemplateList struct {
	Page          *TaskTemplateListQuery `json:"page,omitempty"`
	TaskTemplates []*TaskTemplate        `json:"task_templates"`
}

type TaskTemplateListQuery struct {
	PageQuery
}

func NewTaskTemplate(t *models.TaskTemplate) (task *TaskTemplate, err error) {
	task = &TaskTemplate{
		ID:              t.ID,
		Name:            t.Name,
		Description:     t.Description,
		Type:            t.Type,
		Messages:        NewMessageTemplateList(t.Messages),
		ModelParameters: t.ModelParameters,
		Created:         t.Created,
		Modified:        t.Modified,
	}

	for _, m := range t.Metrics {
		task.Metrics = append(task.Metrics, &Metric{
			Name:        m.Name,
			Description: m.Description,
			Type:        m.Type.String(),
		})
	}

	return task, nil
}

func NewTaskTemplateList(page *models.TaskTemplatePage) (out *TaskTemplateList, err error) {
	out = &TaskTemplateList{
		TaskTemplates: make([]*TaskTemplate, 0, len(page.TaskTemplates)),
	}

	if page.PrevPage != nil {
		out.Page = &TaskTemplateListQuery{
			PageQuery: PageQuery{},
		}

		if out.Page.NextPageToken, err = page.PrevPage.Token(); err != nil {
			return nil, err
		}
	}

	for _, t := range page.TaskTemplates {
		var task *TaskTemplate
		if task, err = NewTaskTemplate(t); err != nil {
			return nil, err
		}
		out.TaskTemplates = append(out.TaskTemplates, task)
	}
	return out, nil
}

type PromptTemplate struct {
	ID       ulid.ULID          `json:"id,omitempty"`
	Name     string             `json:"name"`
	Messages []*MessageTemplate `json:"messages"`
	Created  time.Time          `json:"created,omitempty"`
	Modified time.Time          `json:"modified,omitempty"`
}

type PromptTemplateList struct {
	Page            *PromptTemplateListQuery `json:"page,omitempty"`
	PromptTemplates []*PromptTemplate        `json:"prompt_templates"`
}

type PromptTemplateListQuery struct {
	PageQuery
}

type MessageTemplate struct {
	ID       ulid.ULID `json:"id,omitempty"`
	Role     string    `json:"role"`
	Content  string    `json:"content"`
	Type     string    `json:"type"`
	Created  time.Time `json:"created,omitempty"`
	Modified time.Time `json:"modified,omitempty"`
}

func NewPromptTemplate(t *models.PromptTemplate) (prompt *PromptTemplate, err error) {
	prompt = &PromptTemplate{
		ID:       t.ID,
		Name:     t.Name,
		Messages: NewMessageTemplateList(t.Messages),
		Created:  t.Created,
		Modified: t.Modified,
	}
	return prompt, nil
}

func NewPromptTemplateList(page *models.PromptTemplatePage) (out *PromptTemplateList, err error) {
	out = &PromptTemplateList{
		PromptTemplates: make([]*PromptTemplate, 0, len(page.PromptTemplates)),
	}

	if page.PrevPage != nil {
		out.Page = &PromptTemplateListQuery{
			PageQuery: PageQuery{},
		}

		if out.Page.NextPageToken, err = page.PrevPage.Token(); err != nil {
			return nil, err
		}
	}

	for _, t := range page.PromptTemplates {
		var prompt *PromptTemplate
		if prompt, err = NewPromptTemplate(t); err != nil {
			return nil, err
		}
		out.PromptTemplates = append(out.PromptTemplates, prompt)
	}
	return out, nil
}

func NewMessageTemplate(m *models.MessageTemplate) *MessageTemplate {
	return &MessageTemplate{
		Role:    m.Role.String(),
		Content: m.Content,
		Type:    m.Type.String(),
	}
}

func NewMessageTemplateList(ms []*models.MessageTemplate) []*MessageTemplate {
	out := make([]*MessageTemplate, 0, len(ms))
	for _, m := range ms {
		out = append(out, NewMessageTemplate(m))
	}
	return out
}

func (m *MessageTemplate) Validate(create bool) (err error) {
	if m.Role == "" {
		err = ValidationError(err, MissingField("role"))
	}

	if _, verr := enum.ParseRoleType(m.Role); verr != nil {
		err = ValidationError(err, IncorrectField("role", verr.Error()))
	}

	if m.Content == "" {
		err = ValidationError(err, MissingField("content"))
	}

	if m.Type == "" {
		err = ValidationError(err, MissingField("format"))
	}

	if _, verr := enum.ParseTemplateFormat(m.Type); verr != nil {
		err = ValidationError(err, IncorrectField("format", verr.Error()))
	}

	return err
}

func (m *MessageTemplate) Model() (model *models.MessageTemplate, err error) {
	if m == nil {
		return nil, nil
	}

	model = &models.MessageTemplate{
		Content: m.Content,
	}

	if model.Role, err = enum.ParseRoleType(m.Role); err != nil {
		return nil, ValidationError(err, IncorrectField("role", err.Error()))
	}

	if model.Type, err = enum.ParseTemplateFormat(m.Type); err != nil {
		return nil, ValidationError(err, IncorrectField("format", err.Error()))
	}

	return model, nil
}

// Render the message template with the provided data.
func (m *MessageTemplate) Render(data map[string]any) (s string, err error) {
	var templateFormat enum.TemplateFormat
	if templateFormat, err = enum.ParseTemplateFormat(m.Type); err != nil {
		return "", ValidationError(err, IncorrectField("format", err.Error()))
	}

	var formatter templates.Formatter
	switch templateFormat {
	case enum.TemplateFormatFString:
		formatter = templates.NewFString()
	case enum.TemplateFormatJinja:
		formatter = templates.NewJinja()
	case enum.TemplateFormatGo:
		formatter = templates.NewGoTemplate()
	default:
		panic(fmt.Sprintf("invalid template format: %s", templateFormat))
	}

	var content string
	if content, err = formatter.Render(m.Content, data); err != nil {
		return "", ValidationError(err, IncorrectField("content", err.Error()))
	}

	return fmt.Sprintf("<%s>%s</%s>", m.Role, content, m.Role), nil
}

func (p *PromptTemplate) Model() (model *models.PromptTemplate, err error) {
	if p == nil {
		return nil, nil
	}

	model = &models.PromptTemplate{
		BaseModel: models.BaseModel{
			ID:       p.ID,
			Created:  p.Created,
			Modified: p.Modified,
		},
	}

	if len(p.Messages) > 0 {
		model.Messages = make([]*models.MessageTemplate, 0, len(p.Messages))
		for _, m := range p.Messages {
			if m, verr := m.Model(); verr != nil {
				return nil, verr
			} else {
				model.Messages = append(model.Messages, m)
			}
		}
	}

	return model, nil
}

func (p *PromptTemplate) Validate(create bool) (err error) {
	if p.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if len(p.Messages) == 0 {
		err = ValidationError(err, MissingField("messages"))
	}

	for i, m := range p.Messages {
		if verr := m.Validate(create); verr != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("messages", i, verr.Error()))
		}
	}

	return err
}

func (p *PromptTemplate) Render(data map[string]any) (s string, err error) {
	if p.Messages == nil {
		return "", errors.ErrMissingAssociation
	}

	// Render each message with the provided variables
	var sb strings.Builder
	for _, msg := range p.Messages {
		if msg == nil {
			return "", errors.ErrMissingAssociation
		}
		var message string
		if message, err = msg.Render(data); err != nil {
			return "", err
		}
		sb.WriteString(message)
	}

	return sb.String(), nil
}

func (q *PromptTemplateListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}

func (t *TaskTemplate) Model() (model *models.TaskTemplate, err error) {
	model = &models.TaskTemplate{
		BaseModel: models.BaseModel{
			ID:       t.ID,
			Created:  t.Created,
			Modified: t.Modified,
		},
		Name:            t.Name,
		Description:     t.Description,
		Type:            t.Type,
		ModelParameters: t.ModelParameters,
	}

	if len(t.Messages) > 0 {
		model.Messages = make([]*models.MessageTemplate, 0, len(t.Messages))
		for _, m := range t.Messages {
			if m == nil {
				continue
			}
			if msgModel, verr := m.Model(); verr != nil {
				return nil, verr
			} else {
				model.Messages = append(model.Messages, msgModel)
			}
		}
	}

	if len(t.Metrics) > 0 {
		model.Metrics = make([]*models.Criterion, 0, len(t.Metrics))
		for _, m := range t.Metrics {
			if m == nil {
				continue
			}
			metric := &models.Criterion{
				Name:        m.Name,
				Description: m.Description,
			}
			if metric.Type, err = enum.ParseMetricType(m.Type); err != nil {
				return nil, ValidationError(err, IncorrectField("type", err.Error()))
			}
			model.Metrics = append(model.Metrics, metric)
		}
	}

	return model, nil
}

func (t *TaskTemplate) Validate(create bool) (err error) {
	if t.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if _, verr := enum.ParseTaskType(t.Type); verr != nil {
		err = ValidationError(err, IncorrectField("type", verr.Error()))
	}

	if len(t.Messages) == 0 {
		err = ValidationError(err, MissingField("messages"))
	}

	for i, m := range t.Messages {
		if verr := m.Validate(create); verr != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("messages", i, verr.Error()))
		}
	}

	if len(t.Metrics) == 0 {
		err = ValidationError(err, MissingField("metrics"))
	}

	for i, m := range t.Metrics {
		if verr := m.Validate(create); verr != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("metrics", i, verr.Error()))
		}
	}

	return err
}

func (q *TaskTemplateListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}
