package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"hash"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type Integration struct {
	tidal.BaseModel
	Meta            fields.NullJSONB
	Name            string
	Endpoint        string
	AuthType        string // TODO: Replace string with enum
	Credentials     ulid.NullULID
	ProtocolVersion string
	Capabilities    *Capabilities
	ServerInfo      fields.NullJSONB
	Instructions    sql.NullString
	Status          enum.IntegrationStatus
	LastRefresh     sql.NullTime
	UsageID         ulid.NullULID
}

type Capabilities struct {
	Completions  fields.NullJSONB
	Experimental fields.NullJSONB
	Logging      fields.NullJSONB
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

var (
	_ tidal.Model    = (*Integration)(nil)
	_ tidal.Preparer = (*Integration)(nil)
)

//===========================================================================
// Database Methods
//===========================================================================

var integrationFields = [15]string{
	"id",
	"meta",
	"name",
	"endpoint",
	"auth_type",
	"credentials",
	"protocol_version",
	"capabilities",
	"server_info",
	"instructions",
	"status",
	"last_refresh",
	"usage_id",
	"created",
	"modified",
}

func (i *Integration) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&i.ID,
		&i.Meta,
		&i.Name,
		&i.Endpoint,
		&i.AuthType,
		&i.Credentials,
		&i.ProtocolVersion,
		&i.Capabilities,
		&i.ServerInfo,
		&i.Instructions,
		&i.Status,
		&i.LastRefresh,
		&i.UsageID,
		&i.Created,
		&i.Modified,
	)
}

func (i *Integration) Fields(_ tidal.Operation) []string {
	return integrationFields[:]
}

func (i *Integration) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "meta", Value: i.Meta},
			{Name: "name", Value: i.Name},
			{Name: "endpoint", Value: i.Endpoint},
			{Name: "auth_type", Value: i.AuthType},
			{Name: "credentials", Value: i.Credentials},
			{Name: "protocol_version", Value: i.ProtocolVersion},
			{Name: "capabilities", Value: i.Capabilities},
			{Name: "server_info", Value: i.ServerInfo},
			{Name: "instructions", Value: i.Instructions},
			{Name: "status", Value: i.Status},
			{Name: "last_refresh", Value: i.LastRefresh},
			{Name: "usage_id", Value: i.UsageID},
			{Name: "modified", Value: i.Modified},
			{Name: "id", Value: i.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: i.ID},
			{Name: "meta", Value: i.Meta},
			{Name: "name", Value: i.Name},
			{Name: "endpoint", Value: i.Endpoint},
			{Name: "auth_type", Value: i.AuthType},
			{Name: "credentials", Value: i.Credentials},
			{Name: "protocol_version", Value: i.ProtocolVersion},
			{Name: "capabilities", Value: i.Capabilities},
			{Name: "server_info", Value: i.ServerInfo},
			{Name: "instructions", Value: i.Instructions},
			{Name: "status", Value: i.Status},
			{Name: "last_refresh", Value: i.LastRefresh},
			{Name: "usage_id", Value: i.UsageID},
			{Name: "created", Value: i.Created},
			{Name: "modified", Value: i.Modified},
		}
	}
}

func (i *Integration) Prepare(op tidal.Operation) {
	i.BaseModel.Prepare(op)

	if op == tidal.Create && i.Status == enum.IntegrationStatusUnknown {
		i.Status = enum.IntegrationStatusPending
	}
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
	var compactMeta, compactServerInfo bytes.Buffer
	if err := json.Compact(&compactMeta, i.Meta.JSONB.Normalize()); err != nil {
		compactMeta.Reset()
		compactMeta.Write(i.Meta.JSONB.Normalize())
	}
	if err := json.Compact(&compactServerInfo, i.ServerInfo.JSONB.Normalize()); err != nil {
		compactServerInfo.Reset()
		compactServerInfo.Write(i.ServerInfo.JSONB.Normalize())
	}

	// Not including the BaseModel, Status, or LastRefresh fields
	var buf bytes.Buffer
	buf.Write(compactMeta.Bytes())
	buf.WriteString(i.Name)
	buf.WriteString(i.Endpoint)
	buf.WriteString(i.AuthType)
	buf.WriteString(i.ProtocolVersion)
	if capabilities, err := json.Marshal(i.Capabilities); err == nil {
		buf.Write(capabilities)
	}
	buf.Write(compactServerInfo.Bytes())
	buf.WriteString(i.Instructions.String)

	return buf.Bytes()
}

//===========================================================================
// Copies
//===========================================================================

// Returns a deep copy of the [Integration] including all of the server tools,
// resources, prompts, or any other attached capabilities.
func (i *Integration) DeepCopy() *Integration {
	out := i.Copy()

	return out
}

// Returns a copy of the [Integration] that does not include server tools,
// resources, prompts, or any other attached capabilities.
func (i *Integration) Copy() *Integration {
	out := &Integration{
		BaseModel:       i.BaseModel,
		Name:            i.Name,
		Endpoint:        i.Endpoint,
		AuthType:        i.AuthType,
		Credentials:     i.Credentials,
		ProtocolVersion: i.ProtocolVersion,
		Capabilities:    i.Capabilities.DeepCopy(),
		Instructions:    i.Instructions,
		Status:          i.Status,
		LastRefresh:     i.LastRefresh,
		UsageID:         i.UsageID,
	}

	if i.Meta.Valid {
		out.Meta = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), i.Meta.JSONB...),
		}
	}
	if i.ServerInfo.Valid {
		out.ServerInfo = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), i.ServerInfo.JSONB...),
		}
	}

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
		i.Meta = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), init.GetMeta()...),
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
		i.ServerInfo = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), init.ServerInfo...),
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

	out.Completions = fields.NullJSONB{
		Valid: true,
		JSONB: append(fields.JSONB(nil), c.Completions.JSONB...),
	}
	out.Experimental = fields.NullJSONB{
		Valid: true,
		JSONB: append(fields.JSONB(nil), c.Experimental.JSONB...),
	}
	out.Logging = fields.NullJSONB{
		Valid: true,
		JSONB: append(fields.JSONB(nil), c.Logging.JSONB...),
	}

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
