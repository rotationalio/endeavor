package mcp

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Tool struct {
	ID            ulid.ULID        `json:"id"`
	IntegrationID ulid.ULID        `json:"integration_id"`
	Meta          map[string]any   `json:"_meta,omitempty"`
	Description   string           `json:"description,omitempty"`
	Name          string           `json:"name"`
	Title         string           `json:"title,omitempty"`
	InputSchema   map[string]any   `json:"inputSchema"`
	OutputSchema  map[string]any   `json:"outputSchema,omitempty"`
	Annotations   *ToolAnnotations `json:"annotations,omitempty"`
	Created       time.Time        `json:"created"`
	Modified      time.Time        `json:"modified"`
}

type ToolAnnotations struct {
	DestructiveHint bool   `json:"destructiveHint,omitempty"`
	IdempotentHint  bool   `json:"idempotentHint,omitempty"`
	OpenWorldHint   bool   `json:"openWorldHint,omitempty"`
	ReadOnlyHint    bool   `json:"readOnlyHint,omitempty"`
	Title           string `json:"title,omitempty"`
}

type ToolList struct {
	Page  *paging.Page `json:"page"`
	Tools []*Tool      `json:"tools"`
}

type ToolListQuery struct {
	paging.PageQuery
}

func NewTool(m *models.MCPTool) (out *Tool, err error) {
	out = &Tool{
		ID:            m.ID,
		IntegrationID: m.IntegrationID,
		Description:   m.Description,
		Name:          m.Name,
		Title:         m.Title,
		Created:       m.Created,
		Modified:      m.Modified,
	}
	if !m.Meta.IsNil() {
		out.Meta = make(map[string]any)
		if err = m.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if !m.InputSchema.IsNil() {
		out.InputSchema = make(map[string]any)
		if err = m.InputSchema.UnmarshalTo(&out.InputSchema); err != nil {
			return nil, err
		}
	} else {
		out.InputSchema = make(map[string]any)
	}

	if !m.OutputSchema.IsNil() {
		out.OutputSchema = make(map[string]any)
		if err = m.OutputSchema.UnmarshalTo(&out.OutputSchema); err != nil {
			return nil, err
		}
	}

	if m.Annotations != nil {
		out.Annotations = &ToolAnnotations{
			DestructiveHint: m.Annotations.DestructiveHint,
			IdempotentHint:  m.Annotations.IdempotentHint,
			OpenWorldHint:   m.Annotations.OpenWorldHint,
			ReadOnlyHint:    m.Annotations.ReadOnlyHint,
			Title:           m.Annotations.Title,
		}
	}
	return out, nil
}

func NewToolList(page *models.MCPToolPage) (out *ToolList, err error) {
	out = &ToolList{
		Tools: make([]*Tool, 0, len(page.Tools)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Tools)); err != nil {
		return nil, err
	}

	for _, t := range page.Tools {
		var tool *Tool
		if tool, err = NewTool(t); err != nil {
			return nil, err
		}
		out.Tools = append(out.Tools, tool)
	}
	return out, nil
}

func (t *Tool) Model() (model *models.MCPTool, err error) {
	if t == nil {
		return nil, nil
	}

	model = &models.MCPTool{
		BaseModel: models.BaseModel{
			ID:       t.ID,
			Created:  t.Created,
			Modified: t.Modified,
		},
		IntegrationID: t.IntegrationID,
		Description:   t.Description,
		Name:          t.Name,
		Title:         t.Title,
		InputSchema:   models.JSONB{},
		OutputSchema:  models.JSONB{},
		Annotations:   &models.ToolAnnotations{},
	}

	if t.Meta != nil {
		model.Meta = models.JSONB{}
		if err = model.Meta.MarshalFrom(t.Meta); err != nil {
			return nil, err
		}
	}

	if t.InputSchema != nil {
		model.InputSchema = models.JSONB{}
		if err = model.InputSchema.MarshalFrom(t.InputSchema); err != nil {
			return nil, err
		}
	}

	if t.OutputSchema != nil {
		model.OutputSchema = models.JSONB{}
		if err = model.OutputSchema.MarshalFrom(t.OutputSchema); err != nil {
			return nil, err
		}
	}

	if t.Annotations != nil {
		model.Annotations = &models.ToolAnnotations{
			DestructiveHint: t.Annotations.DestructiveHint,
			IdempotentHint:  t.Annotations.IdempotentHint,
			OpenWorldHint:   t.Annotations.OpenWorldHint,
			ReadOnlyHint:    t.Annotations.ReadOnlyHint,
			Title:           t.Annotations.Title,
		}
	}

	return model, nil
}

func (t *Tool) Validate() error {
	return nil
}
