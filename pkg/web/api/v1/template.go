package api

import (
	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
)

type PromptTemplate struct {
	Messages []*MessageTemplate `json:"messages"`
}

type MessageTemplate struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Type    string `json:"type"`
}

func NewPromptTemplate(t *models.PromptTemplate) *PromptTemplate {
	return &PromptTemplate{
		Messages: NewMessageTemplateList(t.Messages),
	}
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

func (p *PromptTemplate) Model(model *models.PromptTemplate) (err error) {
	if p == nil {
		return nil
	}

	model.Messages = make([]*models.MessageTemplate, 0, len(p.Messages))
	for _, m := range p.Messages {
		if m == nil {
			continue
		}
		if msg, verr := m.Model(); verr != nil {
			return verr
		} else {
			model.Messages = append(model.Messages, msg)
		}
	}

	return nil
}

func (p *PromptTemplate) Validate(create bool) (err error) {
	if len(p.Messages) == 0 {
		err = ValidationError(err, MissingField("messages"))
	}

	for i, m := range p.Messages {
		if verr := m.Validate(create); err != nil {
			err = ValidationError(err, IncorrectFieldAtIndex("messages", i, verr.Error()))
		}
	}

	return err
}
