package models

import (
	"database/sql"
	"database/sql/driver"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

type Integration struct {
	BaseModel
	ServerType      enum.MCPServerType
	StdioParams     StdioParams
	RemoteEndpoint  string
	ProtocolVersion string
	Capabilities    JSONB
	ServerInfo      JSONB
	Instructions    sql.NullString
}

type StdioParams struct {
	Command string
	Args    []string
	Env     map[string]string
}

type ServerCapabilities struct {
	Completions  JSONB
	Experimental JSONB
	Logging      JSONB
	Prompts      *PromptCapability
	Resources    *ResourceCapability
	Tools        *ToolCapability
}

type PromptCapability struct {
	ListChanged bool
}

type ResourceCapability struct {
	ListChanged bool
	Subscribe   bool
}

type ToolCapability struct {
	ListChanged bool
}

type MCPPrompt struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Name          string
	Title         string
	Description   string
	Arguments     JSONB
}

type MCPPromptPage struct {
	Page
	Prompts []*MCPPrompt
}

type PromptArgument struct {
	Description string
	Name        string
	Required    bool
	Title       string
}

type MCPResource struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Description   string
	MimeType      string
	Name          string
	Size          int64
	Title         string
	URI           string
	Annotations   JSONB
}

type MCPResourcePage struct {
	Page
	Resources []*MCPResource
}

type MCPTool struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Description   string
	Name          string
	Title         string
	InputSchema   JSONB
	OutputSchema  JSONB
	Annotations   JSONB
}

type MCPToolPage struct {
	Page
	Tools []*MCPTool
}

type IntegrationsPage struct {
	Page
	Integrations []*Integration
}

var _ Model = (*Integration)(nil)

//===========================================================================
// Database Methods
//===========================================================================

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

func (i *Integration) Scan(scanner Scanner) error {
	return scanner.Scan(
		&i.ID,
		&i.ServerType,
		&i.StdioParams,
		&i.RemoteEndpoint,
		&i.ProtocolVersion,
		&i.Capabilities,
		&i.ServerInfo,
		&i.Instructions,
		&i.Created,
		&i.Modified,
	)
}

func (i *Integration) Params() []any {
	return []any{
		i.ServerType,
		i.StdioParams,
		i.RemoteEndpoint,
		i.ProtocolVersion,
		i.Capabilities,
		i.ServerInfo,
		i.Instructions,
	}
}

func (i *Integration) UpdateParams() []any {
	return []any{
		i.ServerType,
		i.StdioParams,
		i.RemoteEndpoint,
		i.ProtocolVersion,
		i.Capabilities,
		i.ServerInfo,
		i.Instructions,
		i.ID,
	}
}

//===========================================================================
// MCP Prompt / Resource / Tool Database Methods
//===========================================================================

var _ Model = (*MCPPrompt)(nil)
var _ Model = (*MCPResource)(nil)
var _ Model = (*MCPTool)(nil)

func (p *MCPPrompt) Scan(scanner Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.IntegrationID,
		&p.Meta,
		&p.Name,
		&p.Title,
		&p.Description,
		&p.Arguments,
		&p.Created,
		&p.Modified,
	)
}

func (p *MCPPrompt) Params() []any {
	return []any{
		p.ID,
		p.IntegrationID,
		p.Meta,
		p.Name,
		p.Title,
		p.Description,
		p.Arguments,
		p.Created,
		p.Modified,
	}
}

func (p *MCPPrompt) UpdateParams() []any {
	return []any{
		p.IntegrationID,
		p.Meta,
		p.Name,
		p.Title,
		p.Description,
		p.Arguments,
		p.ID,
	}
}

func (r *MCPResource) Scan(scanner Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.IntegrationID,
		&r.Meta,
		&r.Description,
		&r.MimeType,
		&r.Name,
		&r.Size,
		&r.Title,
		&r.URI,
		&r.Annotations,
		&r.Created,
		&r.Modified,
	)
}

func (r *MCPResource) Params() []any {
	return []any{
		r.ID,
		r.IntegrationID,
		r.Meta,
		r.Description,
		r.MimeType,
		r.Name,
		r.Size,
		r.Title,
		r.URI,
		r.Annotations,
		r.Created,
		r.Modified,
	}
}

func (r *MCPResource) UpdateParams() []any {
	return []any{
		r.IntegrationID,
		r.Meta,
		r.Description,
		r.MimeType,
		r.Name,
		r.Size,
		r.Title,
		r.URI,
		r.Annotations,
		r.ID,
	}
}

func (t *MCPTool) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.IntegrationID,
		&t.Meta,
		&t.Description,
		&t.Name,
		&t.Title,
		&t.InputSchema,
		&t.OutputSchema,
		&t.Annotations,
		&t.Created,
		&t.Modified,
	)
}

func (t *MCPTool) Params() []any {
	return []any{
		t.ID,
		t.IntegrationID,
		t.Meta,
		t.Description,
		t.Name,
		t.Title,
		t.InputSchema,
		t.OutputSchema,
		t.Annotations,
		t.Created,
		t.Modified,
	}
}

func (t *MCPTool) UpdateParams() []any {
	return []any{
		t.IntegrationID,
		t.Meta,
		t.Description,
		t.Name,
		t.Title,
		t.InputSchema,
		t.OutputSchema,
		t.Annotations,
		t.ID,
	}
}
