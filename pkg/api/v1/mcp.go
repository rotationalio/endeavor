package api

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type MCPServer struct {
	ToolID          ulid.ULID          `json:"tool_id"`
	ServerType      enum.MCPServerType `json:"server_type"`
	StdioParams     StdioParams        `json:"stdio_params,omitempty"`
	RemoteEndpoint  string             `json:"remote_endpoint,omitempty"`
	ProtocolVersion string             `json:"protocol_version,omitempty"`
	Capabilities    []string           `json:"capabilities,omitempty"`
	ServerInfo      []string           `json:"server_info,omitempty"`
	Instructions    string             `json:"instructions,omitempty"`
	Created         time.Time          `json:"created"`
	Modified        time.Time          `json:"modified"`
}

type StdioParams struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

type MCPServerList struct {
	Page       *Page        `json:"page"`
	MCPServers []*MCPServer `json:"mcp_servers"`
}

type MCPServerListQuery struct {
	PageQuery
}

func NewMCPServer(m *models.MCPServer) (out *MCPServer, err error) {
	out = &MCPServer{
		ToolID:     m.ToolID,
		ServerType: m.ServerType,
		StdioParams: StdioParams{
			Command: m.StdioParams.Command,
			Args:    m.StdioParams.Args,
			Env:     m.StdioParams.Env,
		},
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

func NewMCPServerList(page *models.MCPServerPage) (out *MCPServerList, err error) {
	out = &MCPServerList{
		MCPServers: make([]*MCPServer, 0, len(page.MCPServers)),
	}

	if out.Page, err = NewPage(page.Page, len(page.MCPServers)); err != nil {
		return nil, err
	}

	for _, m := range page.MCPServers {
		var mcp *MCPServer
		if mcp, err = NewMCPServer(m); err != nil {
			return nil, err
		}
		out.MCPServers = append(out.MCPServers, mcp)
	}
	return out, nil
}

// Convert the API type to the database model
func (m *MCPServer) ToModel() (out *models.MCPServer, err error) {
	out = &models.MCPServer{
		ToolID:     m.ToolID,
		ServerType: m.ServerType,
		StdioParams: models.StdioParams{
			Command: m.StdioParams.Command,
			Args:    m.StdioParams.Args,
			Env:     m.StdioParams.Env,
		},
		RemoteEndpoint:  m.RemoteEndpoint,
		ProtocolVersion: m.ProtocolVersion,
		Instructions:    sql.NullString{String: m.Instructions, Valid: m.Instructions != ""},
		Created:         m.Created,
		Modified:        m.Modified,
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

func (m *MCPServer) Validate(create bool) (err error) {
	if create && !m.ToolID.IsZero() {
		err = ValidationError(err, ReadOnlyField("tool_id"))
	}

	if m.ServerType == enum.MCPServerTypeUnknown {
		err = ValidationError(err, ReadOnlyField("server_type"))
	}

	// if type is stdio, validate the stdio params
	if m.ServerType == enum.MCPServerTypeStdio {
		if m.StdioParams.Command == "" {
			err = ValidationError(err, MissingField("stdio_params.command"))
		}

		if len(m.StdioParams.Args) == 0 {
			err = ValidationError(err, MissingField("stdio_params.args"))
		}

		// TODO: Verify if this is required
		if len(m.StdioParams.Env) == 0 {
			err = ValidationError(err, MissingField("stdio_params.env"))
		}
	}

	// if type is remote, validate the remote endpoint
	if m.ServerType == enum.MCPServerTypeRemote {
		if m.RemoteEndpoint == "" {
			err = ValidationError(err, MissingField("remote_endpoint"))
		}
	}
	return err
}
