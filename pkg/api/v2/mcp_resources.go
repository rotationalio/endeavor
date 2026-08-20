package api

// Resource API types and conversions for storev2 MCP resources.

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Resource Types
//=============================================================================

type MCPResource struct {
	DTO
	IntegrationID ulid.ULID      `json:"integration_id"`
	Meta          map[string]any `json:"_meta,omitempty"`
	Description   string         `json:"description,omitempty"`
	MimeType      media.Type     `json:"mimeType,omitempty"`
	Name          string         `json:"name"`
	Size          int64          `json:"size,omitempty"`
	Title         string         `json:"title,omitempty"`
	URI           string         `json:"uri,omitempty"`
	Annotations   *Annotations   `json:"annotations,omitempty"`
	IsDeprecated  bool           `json:"isDeprecated"`
}

type Annotations struct {
	Audience     []Role  `json:"audience,omitempty"`
	LastModified string  `json:"lastModified,omitempty"`
	Priority     float64 `json:"priority,omitempty"`
}

type Role string

type ResourceList struct {
	Page      *paging.Page   `json:"page"`
	Resources []*MCPResource `json:"resources"`
}

type ResourceListQuery struct {
	paging.PageQuery
}

//=============================================================================
// Resource Constructors
//=============================================================================

func NewResource(m *models.MCPResource) (out *MCPResource, err error) {
	out = &MCPResource{
		DTO:           DTO{ID: m.ID, Created: m.Created.Time(), Modified: m.Modified.Time()},
		IntegrationID: m.IntegrationID,
		Description:   m.Description.String,
		MimeType:      m.MimeType,
		Name:          m.Name,
		Size:          m.Size,
		Title:         m.Title,
		URI:           m.URI,
		IsDeprecated:  m.IsDeprecated,
	}

	if m.Meta.Valid {
		out.Meta = make(map[string]any)
		if err = m.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if m.Annotations != nil && len(*m.Annotations) > 0 && (*m.Annotations)[0] != nil {
		a := (*m.Annotations)[0]
		out.Annotations = &Annotations{
			Audience:     make([]Role, 0, len(a.Audience)),
			LastModified: a.LastModified,
			Priority:     a.Priority,
		}
		for _, r := range a.Audience {
			out.Annotations.Audience = append(out.Annotations.Audience, Role(string(r)))
		}
	}
	return out, nil
}

func NewResourceList(resources []*models.MCPResource, page *paging.Page) (out *ResourceList, err error) {
	out = &ResourceList{
		Page:      page,
		Resources: make([]*MCPResource, 0, len(resources)),
	}
	for _, r := range resources {
		var resource *MCPResource
		if resource, err = NewResource(r); err != nil {
			return nil, err
		}
		out.Resources = append(out.Resources, resource)
	}

	return out, nil
}

//=============================================================================
// Resource Conversions
//=============================================================================

func (r *MCPResource) Model() (model *models.MCPResource, err error) {
	if r == nil {
		return nil, nil
	}

	model = &models.MCPResource{
		BaseModel:     tidal.BaseModel{ID: r.ID, Created: fields.Time(r.Created), Modified: fields.Time(r.Modified)},
		IntegrationID: r.IntegrationID,
		Description:   sql.NullString{String: r.Description, Valid: r.Description != ""},
		MimeType:      r.MimeType,
		Name:          r.Name,
		Size:          r.Size,
		Title:         r.Title,
		URI:           r.URI,
		IsDeprecated:  r.IsDeprecated,
	}

	if r.Meta != nil {
		model.Meta.Valid = true
		if err = model.Meta.MarshalFrom(r.Meta); err != nil {
			return nil, err
		}
	}

	if r.Annotations != nil {
		annotation := &models.ResourceAnnotation{
			Audience:     make([]models.Role, 0, len(r.Annotations.Audience)),
			LastModified: r.Annotations.LastModified,
			Priority:     r.Annotations.Priority,
		}

		for _, role := range r.Annotations.Audience {
			annotation.Audience = append(annotation.Audience, models.Role(role))
		}
		annotations := models.ResourceAnnotations{annotation}
		model.Annotations = &annotations
	}

	return model, nil
}
