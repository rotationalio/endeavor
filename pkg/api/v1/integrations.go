package api

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/mcp"
	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Integration struct {
	ID              ulid.ULID              `json:"id"`
	Meta            map[string]any         `json:"_meta,omitempty"`
	Name            string                 `json:"name"`
	Endpoint        string                 `json:"endpoint"`
	Category        string                 `json:"category,omitempty"`
	ProtocolVersion string                 `json:"protocolVersion,omitempty"`
	Capabilities    *Capability            `json:"capabilities,omitempty"`
	ServerInfo      map[string]any         `json:"serverInfo,omitempty"`
	Instructions    string                 `json:"instructions,omitempty"`
	Status          enum.IntegrationStatus `json:"status"`
	AuthRequired    bool                   `json:"authRequired,omitempty"` // True when Status == enum.IntegrationStatusAuthRequired
	Prompts         []*mcp.Prompt          `json:"prompts,omitempty"`
	Resources       []*mcp.Resource        `json:"resources,omitempty"`
	Tools           []*mcp.Tool            `json:"tools,omitempty"`
	Created         time.Time              `json:"created"`
	Modified        time.Time              `json:"modified"`
}

type Capability struct {
	Completions  map[string]any      `json:"completions,omitempty"`
	Experimental map[string]any      `json:"experimental,omitempty"`
	Logging      map[string]any      `json:"logging,omitempty"`
	Prompts      *PromptCapability   `json:"prompts,omitempty"`
	Resources    *ResourceCapability `json:"resources,omitempty"`
	Tools        *ToolCapability     `json:"tools,omitempty"`
}

type PromptCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
}
type ResourceCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
	Subscribe   bool `json:"subscribe,omitempty"`
}
type ToolCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
}

type IntegrationList struct {
	Page         *paging.Page   `json:"page"`
	Integrations []*Integration `json:"integrations"`
}

type IntegrationListQuery struct {
	paging.PageQuery
}

func NewIntegration(m *models.Integration) (out *Integration, err error) {
	out = &Integration{
		ID:              m.ID,
		Name:            m.Name,
		Endpoint:        m.Endpoint,
		Category:        m.Category,
		ProtocolVersion: m.ProtocolVersion,
		Instructions:    m.Instructions.String,
		Status:          m.Status,
		AuthRequired:    m.Status == enum.IntegrationStatusAuthRequired,
		Created:         m.Created,
		Modified:        m.Modified,
	}

	if !m.Meta.IsNil() {
		out.Meta = make(map[string]any)
		if err = m.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if !m.ServerInfo.IsNil() {
		out.ServerInfo = make(map[string]any)
		if err = m.ServerInfo.UnmarshalTo(&out.ServerInfo); err != nil {
			return nil, err
		}
	}

	if m.Capabilities != nil {
		capabilities := &Capability{}

		if !m.Capabilities.Completions.IsNil() {
			capabilities.Completions = map[string]any{}
			if err = m.Capabilities.Completions.UnmarshalTo(&capabilities.Completions); err != nil {
				return nil, err
			}
		}
		if !m.Capabilities.Experimental.IsNil() {
			capabilities.Experimental = map[string]any{}
			if err = m.Capabilities.Experimental.UnmarshalTo(&capabilities.Experimental); err != nil {
				return nil, err
			}
		}
		if !m.Capabilities.Logging.IsNil() {
			capabilities.Logging = map[string]any{}
			if err = m.Capabilities.Logging.UnmarshalTo(&capabilities.Logging); err != nil {
				return nil, err
			}
		}
		if m.Capabilities.Prompts != nil {
			capabilities.Prompts = &PromptCapability{
				ListChanged: m.Capabilities.Prompts.ListChanged,
			}
		}
		if m.Capabilities.Resources != nil {
			capabilities.Resources = &ResourceCapability{
				ListChanged: m.Capabilities.Resources.ListChanged,
				Subscribe:   m.Capabilities.Resources.Subscribe,
			}
		}
		if m.Capabilities.Tools != nil {
			capabilities.Tools = &ToolCapability{
				ListChanged: m.Capabilities.Tools.ListChanged,
			}
		}
		out.Capabilities = capabilities
	}
	return out, nil
}

func NewIntegrationList(page *models.IntegrationsPage) (out *IntegrationList, err error) {
	out = &IntegrationList{
		Integrations: make([]*Integration, 0, len(page.Integrations)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Integrations)); err != nil {
		return nil, err
	}

	for _, m := range page.Integrations {
		var integration *Integration
		if integration, err = NewIntegration(m); err != nil {
			return nil, err
		}
		out.Integrations = append(out.Integrations, integration)
	}
	return out, nil
}

// NewIntegrationDetail creates a new integration detail API type from the database model that includes the prompts, resources, and tools
// associated with the integration.
func NewIntegrationDetail(m *models.Integration) (out *Integration, err error) {
	if out, err = NewIntegration(m); err != nil {
		return nil, err
	}

	if prompts := m.Prompts(); len(prompts) > 0 {
		out.Prompts = make([]*mcp.Prompt, 0, len(prompts))
		for _, p := range prompts {
			var prompt *mcp.Prompt
			if prompt, err = mcp.NewPrompt(p); err != nil {
				return nil, err
			}
			out.Prompts = append(out.Prompts, prompt)
		}
	}

	if resources := m.Resources(); len(resources) > 0 {
		out.Resources = make([]*mcp.Resource, 0, len(resources))
		for _, r := range resources {
			var resource *mcp.Resource
			if resource, err = mcp.NewResource(r); err != nil {
				return nil, err
			}
			out.Resources = append(out.Resources, resource)
		}
	}

	if tools := m.Tools(); len(tools) > 0 {
		out.Tools = make([]*mcp.Tool, 0, len(tools))
		for _, t := range tools {
			var tool *mcp.Tool
			if tool, err = mcp.NewTool(t); err != nil {
				return nil, err
			}
			out.Tools = append(out.Tools, tool)
		}
	}
	return out, nil
}

// Convert the API type to the database model
func (m *Integration) Model() (model *models.Integration, err error) {
	if m == nil {
		return nil, nil
	}

	model = &models.Integration{
		BaseModel: models.BaseModel{
			ID:       m.ID,
			Created:  m.Created,
			Modified: m.Modified,
		},
		Name:            m.Name,
		Endpoint:        m.Endpoint,
		Category:        m.Category,
		ProtocolVersion: m.ProtocolVersion,
		Instructions:    sql.NullString{String: m.Instructions, Valid: m.Instructions != ""},
		Status:          m.Status,
	}

	if m.Meta != nil {
		model.Meta = models.JSONB{}
		if err = model.Meta.MarshalFrom(m.Meta); err != nil {
			return nil, err
		}
	}

	if m.Capabilities != nil {
		capabilities := &models.Capabilities{}

		if len(m.Capabilities.Completions) > 0 {
			capabilities.Completions = models.JSONB{}
			if err = capabilities.Completions.MarshalFrom(m.Capabilities.Completions); err != nil {
				return nil, err
			}
		}
		if len(m.Capabilities.Experimental) > 0 {
			capabilities.Experimental = models.JSONB{}
			if err = capabilities.Experimental.MarshalFrom(m.Capabilities.Experimental); err != nil {
				return nil, err
			}
		}
		if len(m.Capabilities.Logging) > 0 {
			capabilities.Logging = models.JSONB{}
			if err = capabilities.Logging.MarshalFrom(m.Capabilities.Logging); err != nil {
				return nil, err
			}
		}
		if m.Capabilities.Prompts != nil {
			capabilities.Prompts = &models.PromptCapability{
				ListChanged: m.Capabilities.Prompts.ListChanged,
			}
		}
		if m.Capabilities.Resources != nil {
			capabilities.Resources = &models.ResourceCapability{
				ListChanged: m.Capabilities.Resources.ListChanged,
				Subscribe:   m.Capabilities.Resources.Subscribe,
			}
		}
		if m.Capabilities.Tools != nil {
			capabilities.Tools = &models.ToolCapability{
				ListChanged: m.Capabilities.Tools.ListChanged,
			}
		}
		model.Capabilities = capabilities
	}

	if m.ServerInfo != nil {
		model.ServerInfo = models.JSONB{}
		if err = model.ServerInfo.MarshalFrom(m.ServerInfo); err != nil {
			return nil, err
		}
	}
	return model, nil
}

func (m *Integration) Validate(create bool) (err error) {
	if create && !m.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if m.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if m.Endpoint == "" {
		err = ValidationError(err, MissingField("endpoint"))
	}

	if !create && m.Status == enum.IntegrationStatusUnknown {
		err = ValidationError(err, MissingField("status"))
	}

	return err
}
