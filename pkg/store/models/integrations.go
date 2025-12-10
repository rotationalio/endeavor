package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"hash"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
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
	h := sha256.New()
	h.Write(i.HashDataBytes())
	return h
}

// Returns a byte slice of the relevant data for hashing this [Integration].
func (i *Integration) HashDataBytes() []byte {
	// JSON must be compacted for any JSONB fields because Postgres (and
	// possibly other databases) will return JSON stored in a JSONB with extra
	// spaces after the colon separating keys and values and after the comma
	// between the key/value pairs. Fallback is to simply use the JSONB as-is.
	var compactMeta, compactServerInfo *bytes.Buffer
	if err := json.Compact(compactMeta, i.Meta); err != nil {
		compactMeta.Reset()
		compactMeta.Write(i.Meta)
	}
	if err := json.Compact(compactServerInfo, i.ServerInfo); err != nil {
		compactServerInfo.Reset()
		compactServerInfo.Write(i.ServerInfo)
	}

	// Not including the BaseModel, Status, or LastRefresh fields
	var buf *bytes.Buffer
	buf.Write(compactMeta.Bytes())
	buf.Write([]byte(i.Name))
	buf.Write([]byte(i.Endpoint))
	buf.Write([]byte(i.Category))
	buf.Write([]byte(i.ProtocolVersion))
	if capabilities, err := json.Marshal(i.Capabilities); err == nil {
		buf.Write(capabilities)
	}
	buf.Write(compactServerInfo.Bytes())
	buf.Write([]byte(i.Instructions.String))

	return buf.Bytes()
}

//===========================================================================
// Copies
//===========================================================================

// Returns a deep copy of the [Integration] including all of the server tools,
// resources, prompts, or any other attached capabilities.
func (i *Integration) DeepCopy() *Integration {
	out := i.Copy()

	tools := make([]*MCPTool, 0, len(i.Tools()))
	for _, tool := range i.Tools() {
		tools = append(tools, tool.DeepCopy())
	}
	out.SetTools(tools)

	resources := make([]*MCPResource, 0, len(i.Resources()))
	for _, resource := range i.Resources() {
		resources = append(resources, resource.DeepCopy())
	}
	out.SetResources(resources)

	prompts := make([]*MCPPrompt, 0, len(i.Prompts()))
	for _, prompt := range i.Prompts() {
		prompts = append(prompts, prompt.DeepCopy())
	}
	out.SetPrompts(prompts)

	return out
}

// Returns a copy of the [Integration] that does not include server tools,
// resources, prompts, or any other attached capabilities.
func (i *Integration) Copy() *Integration {
	out := &Integration{
		BaseModel:       i.BaseModel,
		Name:            i.Name,
		Endpoint:        i.Endpoint,
		Category:        i.Category,
		ProtocolVersion: i.ProtocolVersion,
		Capabilities:    i.Capabilities.DeepCopy(),
		Instructions:    i.Instructions,
		Status:          i.Status,
		LastRefresh:     i.LastRefresh,
	}

	i.Meta = append(out.Meta, i.Meta...)
	i.ServerInfo = append(out.ServerInfo, i.ServerInfo...)

	return out
}

// Returns a copy of the [Integration] updated with [mcpsdk.InitializeResult]
// values.
func (i *Integration) CopyFromInit(init *mcpsdk.InitializeResult) (copy *Integration, err error) {
	copy = i.Copy()
	if err = copy.UpdateFromInit(init); err != nil {
		return nil, err
	}
	return copy, nil
}

// Updates the [Integration] with [mcpsdk.InitializeResult] values in-place.
func (i *Integration) UpdateFromInit(init *mcpsdk.InitializeResult) (err error) {
	i.LastRefresh = sql.NullTime{Valid: true, Time: time.Now()}

	if init.GetMeta() != nil {
		if i.Meta, err = json.Marshal(init.GetMeta()); err != nil {
			return err
		}
	}

	if init.Capabilities != nil {
		i.Capabilities = &Capabilities{}

		if init.Capabilities.Completions != nil {
			i.Capabilities.Completions = JSONB("{}")
		}

		if init.Capabilities.Experimental != nil {
			i.Capabilities.Experimental = JSONB("{}")
		}

		if init.Capabilities.Logging != nil {
			i.Capabilities.Logging = JSONB("{}")
		}

		i.Capabilities = &Capabilities{}
		if init.Capabilities.Prompts != nil {
			i.Capabilities.Prompts = &PromptCapability{
				ListChanged: init.Capabilities.Prompts.ListChanged,
			}
		}
		if init.Capabilities.Resources != nil {
			i.Capabilities.Resources = &ResourceCapability{
				ListChanged: init.Capabilities.Resources.ListChanged,
				Subscribe:   init.Capabilities.Resources.Subscribe,
			}
		}
		if init.Capabilities.Tools != nil {
			i.Capabilities.Tools = &ToolCapability{
				ListChanged: init.Capabilities.Tools.ListChanged,
			}
		}
	}

	i.Instructions = sql.NullString{Valid: true, String: init.Instructions}

	i.ProtocolVersion = init.ProtocolVersion

	if init.ServerInfo != nil {
		if i.ServerInfo, err = json.Marshal(init.ServerInfo); err != nil {
			return err
		}
	}

	return nil
}

// Returns a deep copy of the [Capabilities].
func (c *Capabilities) DeepCopy() *Capabilities {
	if c == nil {
		return nil
	}

	out := &Capabilities{}

	out.Completions = append(out.Completions, c.Completions...)
	out.Experimental = append(out.Experimental, c.Experimental...)
	out.Logging = append(out.Logging, c.Logging...)

	if c.Prompts != nil {
		out.Prompts = &PromptCapability{
			ListChanged: c.Prompts.ListChanged,
		}
	}

	if c.Resources != nil {
		out.Resources = &ResourceCapability{
			ListChanged: c.Resources.ListChanged,
			Subscribe:   c.Resources.Subscribe,
		}
	}

	if c.Tools != nil {
		out.Tools = &ToolCapability{
			ListChanged: c.Tools.ListChanged,
		}
	}

	return out
}
