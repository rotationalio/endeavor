package mcp

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Prompt struct {
	ID            ulid.ULID         `json:"id"`
	IntegrationID ulid.ULID         `json:"integration_id"`
	Meta          map[string]any    `json:"_meta,omitempty"`
	Name          string            `json:"name"`
	Title         string            `json:"title,omitempty"`
	Description   string            `json:"description,omitempty"`
	Arguments     []*PromptArgument `json:"arguments,omitempty"`
	Created       time.Time         `json:"created"`
	Modified      time.Time         `json:"modified"`
}

type PromptArgument struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name"`
	Required    bool   `json:"required,omitempty"`
	Title       string `json:"title,omitempty"`
}

type PromptList struct {
	Page    *paging.Page `json:"page"`
	Prompts []*Prompt    `json:"prompts"`
}

type PromptListQuery struct {
	paging.PageQuery
}

func NewPrompt(p *models.MCPPrompt) (out *Prompt, err error) {
	out = &Prompt{
		ID:            p.ID,
		IntegrationID: p.IntegrationID,
		Name:          p.Name,
		Title:         p.Title,
		Description:   p.Description,
		Created:       p.Created,
		Modified:      p.Modified,
	}

	if !p.Meta.IsNil() {
		out.Meta = make(map[string]any)
		if err = p.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if len(p.Arguments) > 0 {
		out.Arguments = make([]*PromptArgument, 0, len(p.Arguments))
		for _, a := range p.Arguments {
			arg := &PromptArgument{
				Description: a.Description,
				Name:        a.Name,
				Required:    a.Required,
				Title:       a.Title,
			}
			out.Arguments = append(out.Arguments, arg)
		}
	}
	return out, nil
}

func NewPromptList(page *models.MCPPromptPage) (out *PromptList, err error) {
	out = &PromptList{
		Prompts: make([]*Prompt, 0, len(page.Prompts)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Prompts)); err != nil {
		return nil, err
	}

	for _, p := range page.Prompts {
		var prompt *Prompt
		if prompt, err = NewPrompt(p); err != nil {
			return nil, err
		}
		out.Prompts = append(out.Prompts, prompt)
	}
	return out, nil
}

func (p *Prompt) Model() (model *models.MCPPrompt, err error) {
	if p == nil {
		return nil, nil
	}

	model = &models.MCPPrompt{
		BaseModel: models.BaseModel{
			ID:       p.ID,
			Created:  p.Created,
			Modified: p.Modified,
		},
		IntegrationID: p.IntegrationID,
		Meta:          models.JSONB{},
		Name:          p.Name,
		Title:         p.Title,
		Description:   p.Description,
		Arguments:     models.PromptArguments{},
	}

	if p.Meta != nil {
		model.Meta = models.JSONB{}
		if err = model.Meta.MarshalFrom(p.Meta); err != nil {
			return nil, err
		}
	}

	model.Arguments = make(models.PromptArguments, 0, len(p.Arguments))
	for _, a := range p.Arguments {
		model.Arguments = append(model.Arguments, models.PromptArgument{
			Description: a.Description,
			Name:        a.Name,
			Required:    a.Required,
			Title:       a.Title,
		})
	}

	return model, nil
}

func (p *Prompt) Validate() error {
	return nil
}
