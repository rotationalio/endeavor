package api

// Prompt API types and conversions for storev2 MCP prompts.

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Prompt Types
//=============================================================================

type MCPPrompt struct {
	DTO
	IntegrationID ulid.ULID         `json:"integration_id"`
	Meta          map[string]any    `json:"_meta,omitempty"`
	Name          string            `json:"name"`
	Title         string            `json:"title,omitempty"`
	Description   string            `json:"description,omitempty"`
	Arguments     []*PromptArgument `json:"arguments,omitempty"`
	IsDeprecated  bool              `json:"isDeprecated"`
}

type PromptArgument struct {
	Description string `json:"description,omitempty"`
	Name        string `json:"name"`
	Required    bool   `json:"required,omitempty"`
	Title       string `json:"title,omitempty"`
}

type PromptList struct {
	Page    *paging.Page `json:"page"`
	Prompts []*MCPPrompt `json:"prompts"`
}

type PromptListQuery struct {
	paging.PageQuery
}

//=============================================================================
// Prompt Constructors
//=============================================================================

func NewPrompt(p *models.MCPPrompt) (out *MCPPrompt, err error) {
	out = &MCPPrompt{
		DTO:           DTO{ID: p.ID, Created: p.Created.Time(), Modified: p.Modified.Time()},
		IntegrationID: p.IntegrationID,
		Name:          p.Name,
		Title:         p.Title,
		Description:   p.Description.String,
		IsDeprecated:  p.IsDeprecated,
	}

	if p.Meta.Valid {
		out.Meta = make(map[string]any)
		if err = p.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if p.Arguments != nil && len(*p.Arguments) > 0 {
		out.Arguments = make([]*PromptArgument, 0, len(*p.Arguments))
		for _, a := range *p.Arguments {
			if a == nil {
				continue
			}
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

func NewPromptList(prompts []*models.MCPPrompt, page *paging.Page) (out *PromptList, err error) {
	out = &PromptList{
		Page:    page,
		Prompts: make([]*MCPPrompt, 0, len(prompts)),
	}

	for _, p := range prompts {
		var prompt *MCPPrompt
		if prompt, err = NewPrompt(p); err != nil {
			return nil, err
		}
		out.Prompts = append(out.Prompts, prompt)
	}
	return out, nil
}

//=============================================================================
// Prompt Conversions
//=============================================================================

func (p *MCPPrompt) Model() (model *models.MCPPrompt, err error) {
	if p == nil {
		return nil, nil
	}

	model = &models.MCPPrompt{
		BaseModel:     tidal.BaseModel{ID: p.ID, Created: fields.Time(p.Created), Modified: fields.Time(p.Modified)},
		IntegrationID: p.IntegrationID,
		Name:          p.Name,
		Title:         p.Title,
		Description:   sql.NullString{String: p.Description, Valid: p.Description != ""},
		IsDeprecated:  p.IsDeprecated,
	}

	if p.Meta != nil {
		model.Meta.Valid = true
		if err = model.Meta.MarshalFrom(p.Meta); err != nil {
			return nil, err
		}
	}

	args := make(models.Arguments, 0, len(p.Arguments))
	for _, a := range p.Arguments {
		args = append(args, &models.Argument{
			Description: a.Description,
			Name:        a.Name,
			Required:    a.Required,
			Title:       a.Title,
		})
	}
	model.Arguments = &args

	return model, nil
}
