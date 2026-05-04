package mcp

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Resource struct {
	ID            ulid.ULID      `json:"id"`
	IntegrationID ulid.ULID      `json:"integration_id"`
	Meta          map[string]any `json:"_meta,omitempty"`
	Description   string         `json:"description,omitempty"`
	MimeType      string         `json:"mimeType,omitempty"`
	Name          string         `json:"name"`
	Size          int64          `json:"size,omitempty"`
	Title         string         `json:"title,omitempty"`
	URI           string         `json:"uri,omitempty"`
	Annotations   *Annotations   `json:"annotations,omitempty"`
	Created       time.Time      `json:"created"`
	Modified      time.Time      `json:"modified"`
}

type Annotations struct {
	Audience     []Role  `json:"audience,omitempty"`
	LastModified string  `json:"lastModified,omitempty"`
	Priority     float64 `json:"priority,omitempty"`
}

type Role string

type ResourceList struct {
	Page      *paging.Page `json:"page"`
	Resources []*Resource  `json:"resources"`
}

type ResourceListQuery struct {
	paging.PageQuery
}

func NewResource(m *models.MCPResource) (out *Resource, err error) {
	out = &Resource{
		ID:            m.ID,
		IntegrationID: m.IntegrationID,
		Description:   m.Description,
		MimeType:      m.MimeType,
		Name:          m.Name,
		Size:          m.Size,
		Title:         m.Title,
		URI:           m.URI,
		Created:       m.Created,
		Modified:      m.Modified,
	}

	if !m.Meta.IsNil() {
		out.Meta = make(map[string]any)
		if err = m.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if m.Annotations != nil {
		out.Annotations = &Annotations{
			Audience:     make([]Role, 0, len(m.Annotations.Audience)),
			LastModified: m.Annotations.LastModified,
			Priority:     m.Annotations.Priority,
		}
		for _, r := range m.Annotations.Audience {
			out.Annotations.Audience = append(out.Annotations.Audience, Role(string(r)))
		}
	}
	return out, nil
}

func NewResourceList(page *models.MCPResourcePage) (out *ResourceList, err error) {
	out = &ResourceList{
		Resources: make([]*Resource, 0, len(page.Resources)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Resources)); err != nil {
		return nil, err
	}

	for _, r := range page.Resources {
		var resource *Resource
		if resource, err = NewResource(r); err != nil {
			return nil, err
		}
		out.Resources = append(out.Resources, resource)
	}

	return out, nil
}

func (r *Resource) Model() (model *models.MCPResource, err error) {
	if r == nil {
		return nil, nil
	}

	model = &models.MCPResource{
		BaseModel: models.BaseModel{
			ID:       r.ID,
			Created:  r.Created,
			Modified: r.Modified,
		},
		IntegrationID: r.IntegrationID,
		Meta:          models.JSONB{},
		Description:   r.Description,
		MimeType:      r.MimeType,
		Name:          r.Name,
		Size:          r.Size,
		Title:         r.Title,
		URI:           r.URI,
		Annotations:   &models.Annotations{},
	}

	if r.Meta != nil {
		model.Meta = models.JSONB{}
		if err = model.Meta.MarshalFrom(r.Meta); err != nil {
			return nil, err
		}
	}

	if r.Annotations != nil {
		model.Annotations = &models.Annotations{
			Audience:     make([]models.Role, 0, len(r.Annotations.Audience)),
			LastModified: r.Annotations.LastModified,
			Priority:     r.Annotations.Priority,
		}

		for _, role := range r.Annotations.Audience {
			model.Annotations.Audience = append(model.Annotations.Audience, models.Role(role))
		}
	}

	return model, nil
}

func (r *Resource) Validate() error {
	return nil
}
