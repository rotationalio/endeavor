package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type MCPPrompt struct {
	ID          ulid.ULID         `json:"id"`
	Meta        map[string]any    `json:"_meta,omitempty"`
	Name        string            `json:"name"`
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Arguments   []*PromptArgument `json:"arguments,omitempty"`
	Created     time.Time         `json:"created"`
	Modified    time.Time         `json:"modified"`
}

type PromptArgument struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name"`
	Required    bool   `json:"required,omitempty"`
	Title       string `json:"title,omitempty"`
}

type MCPPromptList struct {
	Page    *Page        `json:"page"`
	Prompts []*MCPPrompt `json:"prompts"`
}

type MCPPromptListQuery struct {
	PageQuery
}

func NewMCPPrompt(p *models.MCPPrompt) (out *MCPPrompt, err error) {
	out = &MCPPrompt{
		ID:          p.ID,
		Name:        p.Name,
		Title:       p.Title,
		Description: p.Description,
		Created:     p.Created,
		Modified:    p.Modified,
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

func NewMCPPromptList(page *models.MCPPromptPage) (out *MCPPromptList, err error) {
	out = &MCPPromptList{
		Prompts: make([]*MCPPrompt, 0, len(page.Prompts)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Prompts)); err != nil {
		return nil, err
	}

	for _, p := range page.Prompts {
		var prompt *MCPPrompt
		if prompt, err = NewMCPPrompt(p); err != nil {
			return nil, err
		}
		out.Prompts = append(out.Prompts, prompt)
	}
	return out, nil
}
