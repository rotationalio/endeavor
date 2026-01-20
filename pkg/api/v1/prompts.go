package api

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/prompts"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Prompts []*Prompt

type Prompt struct {
	Index    uint                `json:"index"`
	Role     string              `json:"role"`
	Template string              `json:"template"`
	Renderer enum.TemplateFormat `json:"renderer"`
}

type PromptPreviewRequest struct {
	TestCaseID ulid.ULID `json:"testcase_id"`
	Prompts    Prompts   `json:"prompts"`
}

type RenderedPrompt struct {
	Prompts []*ChatMessage `json:"prompts"`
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
		Renderer: m.Renderer,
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

	if m.Renderer == enum.TemplateFormatUnknown {
		err = ValidationError(err, MissingField("renderer"))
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

	if m.Renderer != other.Renderer {
		return false
	}

	return true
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

func (p Prompts) Render(data map[string]any) (messages []*ChatMessage, err error) {
	messages = make([]*ChatMessage, 0, len(p))
	for _, m := range p {
		msg := &ChatMessage{
			Role: m.Role,
		}

		if msg.Content, err = prompts.Render(m.Template, m.Renderer, data); err != nil {
			err = ValidationError(err, IncorrectField("template", err.Error()))
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (p *PromptPreviewRequest) Validate() (err error) {
	if p.TestCaseID.IsZero() {
		err = ValidationError(err, MissingField("testcase_id"))
		return err
	}

	if err = p.Prompts.Validate(true); err != nil {
		return err
	}

	return nil
}
