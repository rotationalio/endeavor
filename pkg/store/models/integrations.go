package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
)

type Integration struct {
	BaseModel
	Name            string
	Endpoint        string // Remote MCP server endpoint
	Category        string
	ProtocolVersion string
	Capabilities    *Capabilities
	ServerInfo      JSONB
	Instructions    sql.NullString
	Slug            string // Unique identifier for the integration
	Status          enum.IntegrationStatus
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

func (i *Integration) Scan(scanner Scanner) error {
	return scanner.Scan(
		&i.ID,
		&i.Name,
		&i.Endpoint,
		&i.Category,
		&i.ProtocolVersion,
		&i.Capabilities,
		&i.ServerInfo,
		&i.Instructions,
		&i.Slug,
		&i.Status,
		&i.Created,
		&i.Modified,
	)
}

func (i *Integration) Params() []any {
	return []any{

		i.Name,
		i.Endpoint,
		i.Category,
		i.ProtocolVersion,
		i.Capabilities,
		i.ServerInfo,
		i.Instructions,
		i.Slug,
		i.Status,
	}
}

func (i *Integration) UpdateParams() []any {
	return []any{
		i.Name,
		i.Endpoint,
		i.Category,
		i.ProtocolVersion,
		i.Capabilities,
		i.ServerInfo,
		i.Instructions,
		i.Slug,
		i.Status,
		i.ID,
	}
}
