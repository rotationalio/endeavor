package models

import (
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"hash"

	"go.rtnl.ai/endeavor/pkg/enum"
)

type Integration struct {
	BaseModel
	Meta            JSONB
	Name            string
	Endpoint        string // Remote MCP server endpoint
	Category        string
	ProtocolVersion string
	Capabilities    *Capabilities
	ServerInfo      JSONB
	Instructions    sql.NullString
	Status          enum.IntegrationStatus
	LastRefresh     sql.NullTime
	prompts         []*MCPPrompt
	resources       []*MCPResource
	tools           []*MCPTool
}

type Capabilities struct {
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

type IntegrationsPage struct {
	Page
	Integrations []*Integration
}

var _ Model = (*Integration)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (c *Capabilities) Scan(src any) error {
	var j JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(c)
}

func (c Capabilities) Value() (driver.Value, error) {
	var j JSONB
	if err := j.MarshalFrom(c); err != nil {
		return nil, err
	}
	return j.Value()
}

func (i *Integration) Prepare() (created bool, err error) {
	if i.Status == enum.IntegrationStatusUnknown {
		i.Status = enum.IntegrationStatusPending
	}
	return i.BaseModel.Prepare()
}

func (i *Integration) Scan(scanner Scanner) error {
	return scanner.Scan(
		&i.ID,
		&i.Meta,
		&i.Name,
		&i.Endpoint,
		&i.Category,
		&i.ProtocolVersion,
		&i.Capabilities,
		&i.ServerInfo,
		&i.Instructions,
		&i.Status,
		&i.LastRefresh,
		&i.Created,
		&i.Modified,
	)
}

func (i *Integration) Params() []any {
	return []any{
		i.ID,
		i.Meta,
		i.Name,
		i.Endpoint,
		i.Category,
		i.ProtocolVersion,
		i.Capabilities,
		i.ServerInfo,
		i.Instructions,
		i.Status,
		i.LastRefresh,
		i.Created,
		i.Modified,
	}
}

func (i *Integration) UpdateParams() []any {
	return []any{
		i.Meta,
		i.Name,
		i.Endpoint,
		i.Category,
		i.ProtocolVersion,
		i.Capabilities,
		i.ServerInfo,
		i.Instructions,
		i.Status,
		i.LastRefresh,
		i.Modified,
		i.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

func (i *Integration) SetPrompts(prompts []*MCPPrompt) {
	i.prompts = prompts
}

func (i *Integration) Prompts() []*MCPPrompt {
	return i.prompts
}

func (i *Integration) SetResources(resources []*MCPResource) {
	i.resources = resources
}

func (i *Integration) Resources() []*MCPResource {
	return i.resources
}

func (i *Integration) SetTools(tools []*MCPTool) {
	i.tools = tools
}

func (i *Integration) Tools() []*MCPTool {
	return i.tools
}

//===========================================================================
// Hashing
//===========================================================================

// Returns an SHA256 hash for the [Integration] suitable for comparing two
// instances' data.
func (i *Integration) Hash() hash.Hash {
	// Not hashing the BaseModel, Status, or LastRefresh fields
	h := sha256.New()

	h.Write(i.Meta)
	h.Write([]byte(i.Name))
	h.Write([]byte(i.Endpoint))
	h.Write([]byte(i.Category))
	h.Write([]byte(i.ProtocolVersion))
	if capabilities, err := json.Marshal(i.Capabilities); err == nil {
		h.Write(capabilities)
	}
	h.Write(i.ServerInfo)
	h.Write([]byte(i.Instructions.String))

	return h
}
