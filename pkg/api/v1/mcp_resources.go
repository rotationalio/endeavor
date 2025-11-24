package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type MCPResource struct {
	ID          ulid.ULID      `json:"id"`
	Meta        map[string]any `json:"_meta,omitempty"`
	Description string         `json:"description,omitempty"`
	MimeType    string         `json:"mimeType,omitempty"`
	Name        string         `json:"name"`
	Size        int64          `json:"size,omitempty"`
	Title       string         `json:"title,omitempty"`
	URI         string         `json:"uri,omitempty"`
	Annotations *Annotations   `json:"annotations,omitempty"`
	Created     time.Time      `json:"created"`
	Modified    time.Time      `json:"modified"`
}

type Annotations struct {
	Audience     []Role  `json:"audience,omitempty"`
	LastModified string  `json:"lastModified,omitempty"`
	Priority     float64 `json:"priority,omitempty"`
}

type Role string

type MCPResourceList struct {
	Page      *Page          `json:"page"`
	Resources []*MCPResource `json:"resources"`
}

type MCPResourceListQuery struct {
	PageQuery
}

func NewMCPResource(m *models.MCPResource) (out *MCPResource, err error) {
	out = &MCPResource{
		ID:          m.ID,
		Description: m.Description,
		MimeType:    m.MimeType,
		Name:        m.Name,
		Size:        m.Size,
		Title:       m.Title,
		URI:         m.URI,
		Created:     m.Created,
		Modified:    m.Modified,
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

func NewMCPResourceList(page *models.MCPResourcePage) (out *MCPResourceList, err error) {
	out = &MCPResourceList{
		Resources: make([]*MCPResource, 0, len(page.Resources)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Resources)); err != nil {
		return nil, err
	}

	for _, r := range page.Resources {
		var resource *MCPResource
		if resource, err = NewMCPResource(r); err != nil {
			return nil, err
		}
		out.Resources = append(out.Resources, resource)
	}

	return out, nil
}
