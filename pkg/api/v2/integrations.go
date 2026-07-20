package api

// Integration API types and conversions for storev2 integrations.

import (
	"database/sql"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
)

//=============================================================================
// Integration Types
//=============================================================================

type Integration struct {
	DTO
	Meta            map[string]any    `json:"_meta,omitempty"`
	Name            string            `json:"name"`
	Endpoint        string            `json:"endpoint"`
	ProtocolVersion string            `json:"protocolVersion,omitempty"`
	Capabilities    *Capability       `json:"capabilities,omitempty"`
	ServerInfo      map[string]any    `json:"serverInfo,omitempty"`
	Instructions    string            `json:"instructions,omitempty"`
	Status          clienttype.Status `json:"status"`
	Prompts         []*MCPPrompt      `json:"prompts,omitempty"`
	Resources       []*MCPResource    `json:"resources,omitempty"`
	Tools           []*MCPTool        `json:"tools,omitempty"`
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

//=============================================================================
// Integration Constructors
//=============================================================================

func NewIntegration(m *models.Integration) (out *Integration, err error) {
	out = &Integration{
		DTO:             DTO{ID: m.ID, Created: m.Created.Time(), Modified: m.Modified.Time()},
		Name:            m.Name,
		Endpoint:        m.Endpoint.String,
		ProtocolVersion: m.ProtocolVersion.String,
		Instructions:    m.Instructions.String,
		Status:          m.Status,
	}

	if m.Meta.Valid {
		out.Meta = make(map[string]any)
		if err = m.Meta.UnmarshalTo(&out.Meta); err != nil {
			return nil, err
		}
	}

	if m.ServerInfo.Valid {
		out.ServerInfo = make(map[string]any)
		if err = m.ServerInfo.UnmarshalTo(&out.ServerInfo); err != nil {
			return nil, err
		}
	}

	if m.Capabilities != nil {
		capabilities := &Capability{}

		if m.Capabilities.Completions.Valid {
			capabilities.Completions = map[string]any{}
			if err = m.Capabilities.Completions.UnmarshalTo(&capabilities.Completions); err != nil {
				return nil, err
			}
		}
		if m.Capabilities.Experimental.Valid {
			capabilities.Experimental = map[string]any{}
			if err = m.Capabilities.Experimental.UnmarshalTo(&capabilities.Experimental); err != nil {
				return nil, err
			}
		}
		if m.Capabilities.Logging.Valid {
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

func NewIntegrationList(integrations []*models.Integration, page *paging.Page) (out *IntegrationList, err error) {
	out = &IntegrationList{
		Page:         page,
		Integrations: make([]*Integration, 0, len(integrations)),
	}

	for _, m := range integrations {
		var integration *Integration
		if integration, err = NewIntegration(m); err != nil {
			return nil, err
		}
		out.Integrations = append(out.Integrations, integration)
	}
	return out, nil
}

func NewIntegrationDetail(m *models.Integration, prompts []*MCPPrompt, resources []*MCPResource, tools []*MCPTool) (out *Integration, err error) {
	if out, err = NewIntegration(m); err != nil {
		return nil, err
	}
	out.Prompts = prompts
	out.Resources = resources
	out.Tools = tools
	return out, nil
}

//=============================================================================
// Integration Conversions
//=============================================================================

func (m *Integration) Model() (model *models.Integration, err error) {
	if m == nil {
		return nil, nil
	}

	model = &models.Integration{
		BaseModel:       tidal.BaseModel{ID: m.ID, Created: fields.Time(m.Created), Modified: fields.Time(m.Modified)},
		Name:            m.Name,
		Endpoint:        sql.NullString{String: m.Endpoint, Valid: m.Endpoint != ""},
		ProtocolVersion: sql.NullString{String: m.ProtocolVersion, Valid: m.ProtocolVersion != ""},
		Instructions:    sql.NullString{String: m.Instructions, Valid: m.Instructions != ""},
		Status:          m.Status,
	}

	if m.Meta != nil {
		model.Meta = fields.NullJSONB{}
		if err = model.Meta.MarshalFrom(m.Meta); err != nil {
			return nil, err
		}
	}

	if m.Capabilities != nil {
		capabilities := &models.Capabilities{}

		if len(m.Capabilities.Completions) > 0 {
			capabilities.Completions = fields.NullJSONB{}
			if err = capabilities.Completions.MarshalFrom(m.Capabilities.Completions); err != nil {
				return nil, err
			}
		}
		if len(m.Capabilities.Experimental) > 0 {
			capabilities.Experimental = fields.NullJSONB{}
			if err = capabilities.Experimental.MarshalFrom(m.Capabilities.Experimental); err != nil {
				return nil, err
			}
		}
		if len(m.Capabilities.Logging) > 0 {
			capabilities.Logging = fields.NullJSONB{}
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
		model.ServerInfo = fields.NullJSONB{}
		if err = model.ServerInfo.MarshalFrom(m.ServerInfo); err != nil {
			return nil, err
		}
	}
	return model, nil
}

//=============================================================================
// Integration Validation
//=============================================================================

func (m *Integration) Validate(method string) (err error) {
	err = m.DTO.Validate(method)

	if m.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	if m.Endpoint == "" {
		err = errors.ValidationError(err, errors.MissingField("endpoint"))
	}

	if method != http.MethodPost && m.Status == clienttype.StatusUnknown {
		err = errors.ValidationError(err, errors.MissingField("status"))
	}

	return err
}
