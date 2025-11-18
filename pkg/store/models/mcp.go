package models

import (
	"database/sql"
	"database/sql/driver"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

type MCPServer struct {
	ToolID          ulid.ULID
	ServerType      enum.MCPServerType
	StdioParams     StdioParams
	RemoteEndpoint  string
	ProtocolVersion string
	Capabilities    JSONB
	ServerInfo      JSONB
	Instructions    sql.NullString
	Created         time.Time
	Modified        time.Time
}

type StdioParams struct {
	Command string
	Args    []string
	Env     map[string]string
}

type MCPServerPage struct {
	Page
	MCPServers []*MCPServer
}

//===========================================================================
// Database Methods
//===========================================================================

func (m *MCPServer) Prepare() (created bool, err error) {
	if m.ToolID.IsZero() {
		return false, errors.ErrMissingAssociation
	}

	return true, nil
}

// Scan stdio params from a JSONB value.
func (s *StdioParams) Scan(src any) error {
	var j JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(s)
}

// Get the value of the stdio params as a JSONB value.
func (s StdioParams) Value() (driver.Value, error) {
	var j JSONB
	if err := j.MarshalFrom(s); err != nil {
		return nil, err
	}
	return j.Value()
}

func (m *MCPServer) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ToolID,
		&m.ServerType,
		&m.StdioParams,
		&m.RemoteEndpoint,
		&m.ProtocolVersion,
		&m.Capabilities,
		&m.ServerInfo,
		&m.Instructions,
		&m.Created,
		&m.Modified,
	)
}

func (m *MCPServer) Params() []any {
	return []any{
		m.ToolID,
		m.ServerType,
		m.StdioParams,
		m.RemoteEndpoint,
		m.ProtocolVersion,
		m.Capabilities,
		m.ServerInfo,
		m.Instructions,
	}
}

func (m *MCPServer) UpdateParams() []any {
	return []any{
		m.ServerType,
		m.StdioParams,
		m.RemoteEndpoint,
		m.ProtocolVersion,
		m.Capabilities,
		m.ServerInfo,
		m.Instructions,
		m.ToolID,
	}
}
