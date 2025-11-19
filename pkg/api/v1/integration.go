package api

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Integration struct {
	ID              ulid.ULID          `json:"id"`
	ServerType      enum.MCPServerType `json:"server_type"`
	RemoteEndpoint  string             `json:"remote_endpoint,omitempty"`
	ProtocolVersion string             `json:"protocol_version,omitempty"`
	Capabilities    []string           `json:"capabilities,omitempty"`
	ServerInfo      []string           `json:"server_info,omitempty"`
	Instructions    string             `json:"instructions,omitempty"`
	Created         time.Time          `json:"created"`
	Modified        time.Time          `json:"modified"`
}

type IntegrationList struct {
	Page         *Page          `json:"page"`
	Integrations []*Integration `json:"integrations"`
}

type IntegrationListQuery struct {
	PageQuery
}

func NewIntegration(m *models.Integration) (out *Integration, err error) {
	out = &Integration{
		ID:              m.ID,
		ServerType:      m.ServerType,
		RemoteEndpoint:  m.RemoteEndpoint,
		ProtocolVersion: m.ProtocolVersion,
		Instructions:    m.Instructions.String,
		Created:         m.Created,
		Modified:        m.Modified,
	}

	if !m.Capabilities.IsNil() {
		out.Capabilities = make([]string, 0)
		if err = m.Capabilities.UnmarshalTo(&out.Capabilities); err != nil {
			return nil, err
		}

		if !m.ServerInfo.IsNil() {
			out.ServerInfo = make([]string, 0)
			if err = m.ServerInfo.UnmarshalTo(&out.ServerInfo); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func NewIntegrationList(page *models.IntegrationsPage) (out *IntegrationList, err error) {
	out = &IntegrationList{
		Integrations: make([]*Integration, 0, len(page.Integrations)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Integrations)); err != nil {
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

// Convert the API type to the database model
func (m *Integration) ToModel() (out *models.Integration, err error) {
	out = &models.Integration{
		BaseModel: models.BaseModel{
			ID:       m.ID,
			Created:  m.Created,
			Modified: m.Modified,
		},
		ServerType:      m.ServerType,
		RemoteEndpoint:  m.RemoteEndpoint,
		ProtocolVersion: m.ProtocolVersion,
		Instructions:    sql.NullString{String: m.Instructions, Valid: m.Instructions != ""},
	}

	if len(m.Capabilities) > 0 {
		out.Capabilities = models.JSONB{}
		if err = out.Capabilities.MarshalFrom(m.Capabilities); err != nil {
			return nil, err
		}
	}

	if len(m.ServerInfo) > 0 {
		out.ServerInfo = models.JSONB{}
		if err = out.ServerInfo.MarshalFrom(m.ServerInfo); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (m *Integration) Validate(create bool) (err error) {
	if create && !m.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if m.RemoteEndpoint == "" {
		err = ValidationError(err, MissingField("remote_endpoint"))
	}
	return err
}
