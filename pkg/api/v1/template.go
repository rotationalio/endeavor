package api

import (
	"fmt"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/templates"
	"go.rtnl.ai/ulid"
)

type TaskTemplate struct {
	ID              ulid.ULID      `json:"id,omitempty"`
	Name            string         `json:"name"`
	Description     string         `json:"description"`
	Type            enum.TaskType  `json:"type"`
	Prompts         Prompts        `json:"prompts"`
	Metrics         []*Metric      `json:"metrics"`
	ModelParameters map[string]any `json:"model_parameters,omitempty"`
	Created         time.Time      `json:"created,omitempty"`
	Modified        time.Time      `json:"modified,omitempty"`
}

type TaskTemplateList struct {
	Page          *Page           `json:"page,omitempty"`
	TaskTemplates []*TaskTemplate `json:"task_templates"`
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
		ModelParameters: t.ModelParameters,
		Created:         t.Created,
		Modified:        t.Modified,
	}

	if task.Prompts, err = NewPrompts(t.Prompts); err != nil {
		return nil, err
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

	if out.Page, err = NewPage(page.Page, len(page.TaskTemplates)); err != nil {
		return nil, err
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

type Prompts []*Prompt

type Prompt struct {
	Index    uint   `json:"index"`
	Role     string `json:"role"`
	Template string `json:"template"`
	Renderer string `json:"renderer"`
}

func NewPrompts(p models.Prompts) (prompts Prompts, err error) {
	if p == nil {
		return nil, nil
	}

	prompts = make(Prompts, 0, len(p))
	for _, m := range p {
		prompts = append(prompts, NewPrompt(m))
	}

	return prompts, nil
}

func NewPrompt(m *models.Prompt) *Prompt {
	return &Prompt{
		Index:    m.Index,
		Role:     m.Role.String(),
		Template: m.Template,
		Renderer: m.Renderer.String(),
	}
}

func (m *Prompt) Validate(create bool) (err error) {
	if m.Role == "" {
		err = ValidationError(err, MissingField("role"))
	}

	if _, verr := enum.ParseRoleType(m.Role); verr != nil {
		err = ValidationError(err, IncorrectField("role", verr.Error()))
	}

	if m.Template == "" {
		err = ValidationError(err, MissingField("template"))
	}

	if m.Renderer == "" {
		err = ValidationError(err, MissingField("renderer"))
	}

	if _, verr := enum.ParseTemplateFormat(m.Renderer); verr != nil {
		err = ValidationError(err, IncorrectField("renderer", verr.Error()))
	}

	return err
}

func (p *Prompt) Model() (model *models.Prompt, err error) {
	if p == nil {
		return nil, nil
	}

	model = &models.Prompt{
		Index:    p.Index,
		Template: p.Template,
	}

	if model.Role, err = enum.ParseRoleType(p.Role); err != nil {
		return nil, ValidationError(err, IncorrectField("role", err.Error()))
	}

	if model.Renderer, err = enum.ParseTemplateFormat(p.Renderer); err != nil {
		return nil, ValidationError(err, IncorrectField("renderer", err.Error()))
	}

	return model, nil
}

func (m *Prompt) Equals(other *models.Prompt) bool {
	if m == nil || other == nil {
		return m == nil && other == nil
	}

	if m.Index != other.Index {
		return false
	}

	if m.Role != other.Role.String() {
		return false
	}

	if m.Template != other.Template {
		return false
	}

	if m.Renderer != other.Renderer.String() {
		return false
	}

	return true
}

// Render the message template with the provided data.
func (m *Prompt) Render(data map[string]any) (s string, err error) {
	var templateFormat enum.TemplateFormat
	if templateFormat, err = enum.ParseTemplateFormat(m.Renderer); err != nil {
		return "", ValidationError(err, IncorrectField("renderer", err.Error()))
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
	if content, err = formatter.Render(m.Template, data); err != nil {
		return "", ValidationError(err, IncorrectField("template", err.Error()))
	}

	return fmt.Sprintf("<%s>%s</%s>", m.Role, content, m.Role), nil
}

func (p Prompts) Model() (model models.Prompts, err error) {
	if p == nil {
		return nil, nil
	}

	model = make(models.Prompts, 0, len(p))
	for _, m := range p {
		if m, verr := m.Model(); verr != nil {
			return nil, verr
		} else {
			model = append(model, m)
		}
	}

	return model, nil
}

func (p Prompts) Validate(create bool) (err error) {
	for i, m := range p {
		if verr := m.Validate(create); verr != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("prompts", i, verr.Error()))
		}
	}

	return err
}

// Return true if the prompt template is equal to a model from the database to support
// update operations.
func (p Prompts) Equals(other models.Prompts) bool {
	if p == nil || other == nil {
		return p == nil && other == nil
	}

	if len(p) != len(other) {
		return false
	}

	for i, m := range p {
		if !m.Equals(other[i]) {
			return false
		}
	}

	return true
}

func (p Prompts) Render(data map[string]any) (s string, err error) {
	// Render each message with the provided variables
	var sb strings.Builder
	for _, msg := range p {
		var message string
		if message, err = msg.Render(data); err != nil {
			return "", err
		}
		sb.WriteString(message)
	}

	return sb.String(), nil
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

	if len(t.Prompts) > 0 {
		model.Prompts = make(models.Prompts, 0, len(t.Prompts))
		for _, m := range t.Prompts {
			if m == nil {
				continue
			}
			if msgModel, verr := m.Model(); verr != nil {
				return nil, verr
			} else {
				model.Prompts = append(model.Prompts, msgModel)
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

	if len(t.Prompts) == 0 {
		err = ValidationError(err, MissingField("prompts"))
	}

	for i, m := range t.Prompts {
		if verr := m.Validate(create); verr != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("prompts", i, verr.Error()))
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
