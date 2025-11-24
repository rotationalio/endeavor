package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type MCPTool struct {
	ID           ulid.ULID        `json:"id"`
	Meta         map[string]any   `json:"_meta,omitempty"`
	Description  string           `json:"description,omitempty"`
	Name         string           `json:"name"`
	Title        string           `json:"title,omitempty"`
	InputSchema  map[string]any   `json:"inputSchema"`
	OutputSchema map[string]any   `json:"outputSchema,omitempty"`
	Annotations  *ToolAnnotations `json:"annotations,omitempty"`
	Created      time.Time        `json:"created"`
	Modified     time.Time        `json:"modified"`
}

type ToolAnnotations struct {
	DestructiveHint bool   `json:"destructiveHint,omitempty"`
	IdempotentHint  bool   `json:"idempotentHint,omitempty"`
	OpenWorldHint   bool   `json:"openWorldHint,omitempty"`
	ReadOnlyHint    bool   `json:"readOnlyHint,omitempty"`
	Title           string `json:"title,omitempty"`
}

type MCPToolList struct {
	Page  *Page      `json:"page"`
	Tools []*MCPTool `json:"tools"`
}

type MCPToolListQuery struct {
	PageQuery
}

func NewMCPTool(m *models.MCPTool) (out *MCPTool, err error) {
	out = &MCPTool{
		ID:          m.ID,
		Description: m.Description,
		Name:        m.Name,
		Title:       m.Title,
		Created:     m.Created,
		Modified:    m.Modified,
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

func NewMCPToolList(page *models.MCPToolPage) (out *MCPToolList, err error) {
	out = &MCPToolList{
		Tools: make([]*MCPTool, 0, len(page.Tools)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Tools)); err != nil {
		return nil, err
	}

	for _, t := range page.Tools {
		var tool *MCPTool
		if tool, err = NewMCPTool(t); err != nil {
			return nil, err
		}
		out.Tools = append(out.Tools, tool)
	}
	return out, nil
}
