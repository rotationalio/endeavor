package api

// Tool API types and conversions for storev2 MCP tools.

import (
	"database/sql"
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Tool Types
//=============================================================================

type MCPTool struct {
	DTO
	IntegrationID ulid.ULID        `json:"integration_id"`
	Meta          map[string]any   `json:"_meta,omitempty"`
	Description   string           `json:"description,omitempty"`
	Name          string           `json:"name"`
	Title         string           `json:"title,omitempty"`
	InputSchema   map[string]any   `json:"inputSchema"`
	OutputSchema  map[string]any   `json:"outputSchema,omitempty"`
	Annotations   *ToolAnnotations `json:"annotations,omitempty"`
	IsDeprecated  bool             `json:"isDeprecated"`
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
	Tools []*MCPTool   `json:"tools"`
}

type ToolListQuery struct {
	paging.PageQuery
}

//=============================================================================
// Tool Constructors
//=============================================================================

func NewTool(m *models.MCPTool) (out *MCPTool, err error) {
	out = &MCPTool{
		DTO:           DTO{ID: m.ID, Created: m.Created.Time(), Modified: m.Modified.Time()},
		IntegrationID: m.IntegrationID,
		Description:   m.Description.String,
		Name:          m.Name,
		Title:         m.Title,
		IsDeprecated:  m.IsDeprecated,
	}
	if m.Meta.Valid {
		out.Meta = make(map[string]any)
		if err = m.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	out.InputSchema = make(map[string]any)
	if m.InputSchema != nil && m.InputSchema.Data.Valid {
		if err = json.Unmarshal([]byte(m.InputSchema.Data.String), &out.InputSchema); err != nil {
			return nil, err
		}
	} else if m.InputSchemaID.Valid {
		out.InputSchema["id"] = m.InputSchemaID.ULID.String()
	}
	if m.OutputSchema != nil && m.OutputSchema.Data.Valid {
		if err = json.Unmarshal([]byte(m.OutputSchema.Data.String), &out.OutputSchema); err != nil {
			return nil, err
		}
	} else if m.OutputSchemaID.Valid {
		out.OutputSchema = map[string]any{"id": m.OutputSchemaID.ULID.String()}
	}

	if m.Annotations != nil && len(*m.Annotations) > 0 && (*m.Annotations)[0] != nil {
		a := (*m.Annotations)[0]
		out.Annotations = &ToolAnnotations{
			DestructiveHint: a.DestructiveHint,
			IdempotentHint:  a.IdempotentHint,
			OpenWorldHint:   a.OpenWorldHint,
			ReadOnlyHint:    a.ReadOnlyHint,
			Title:           a.Title,
		}
	}
	return out, nil
}

func NewToolList(tools []*models.MCPTool, page *paging.Page) (out *ToolList, err error) {
	out = &ToolList{
		Page:  page,
		Tools: make([]*MCPTool, 0, len(tools)),
	}

	for _, t := range tools {
		var tool *MCPTool
		if tool, err = NewTool(t); err != nil {
			return nil, err
		}
		out.Tools = append(out.Tools, tool)
	}
	return out, nil
}

//=============================================================================
// Tool Conversions
//=============================================================================

func (t *MCPTool) Model() (model *models.MCPTool, err error) {
	if t == nil {
		return nil, nil
	}

	model = &models.MCPTool{
		BaseModel:     tidal.BaseModel{ID: t.ID, Created: fields.Time(t.Created), Modified: fields.Time(t.Modified)},
		IntegrationID: t.IntegrationID,
		Description:   sql.NullString{String: t.Description, Valid: t.Description != ""},
		Name:          t.Name,
		Title:         t.Title,
		IsDeprecated:  t.IsDeprecated,
	}

	if t.Meta != nil {
		model.Meta.Valid = true
		if err = model.Meta.MarshalFrom(t.Meta); err != nil {
			return nil, err
		}
	}

	if schemaID, ok := t.InputSchema["id"].(string); ok {
		if model.InputSchemaID.ULID, err = ulid.Parse(schemaID); err != nil {
			return nil, err
		}
		model.InputSchemaID.Valid = true
	}

	if t.OutputSchema != nil {
		if schemaID, ok := t.OutputSchema["id"].(string); ok {
			if model.OutputSchemaID.ULID, err = ulid.Parse(schemaID); err != nil {
				return nil, err
			}
			model.OutputSchemaID.Valid = true
		}
	}

	if t.Annotations != nil {
		annotation := &models.ToolAnnotation{
			DestructiveHint: t.Annotations.DestructiveHint,
			IdempotentHint:  t.Annotations.IdempotentHint,
			OpenWorldHint:   t.Annotations.OpenWorldHint,
			ReadOnlyHint:    t.Annotations.ReadOnlyHint,
			Title:           t.Annotations.Title,
		}
		annotations := models.ToolAnnotations{annotation}
		model.Annotations = &annotations
	}

	return model, nil
}
