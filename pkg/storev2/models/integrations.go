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
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

//=============================================================================
// Integration
//=============================================================================

type Integration struct {
	tidal.BaseModel
	Meta            fields.NullJSONB
	Name            string
	Endpoint        sql.NullString
	AuthType        client.AuthType
	Credentials     ulid.NullULID
	ProtocolVersion sql.NullString
	Capabilities    *Capabilities
	ServerInfo      fields.NullJSONB
	Instructions    sql.NullString
	Status          enum.IntegrationStatus
	LastRefresh     sql.NullTime
	UsageID         ulid.NullULID
}

var (
	_ tidal.Model    = (*Integration)(nil)
	_ tidal.Preparer = (*Integration)(nil)
)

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

// Returns an SHA256 hash for the [Integration] suitable for comparing two
// instances' data.
func (i *Integration) Hash() hash.Hash {
	h := sha256.New()
	h.Write(i.HashDataBytes())
	return h
}

// Returns a byte slice of the relevant data for hashing this [Integration].
func (i *Integration) HashDataBytes() []byte {
	// Not including the BaseModel, Status, or LastRefresh fields
	var buf bytes.Buffer
	if i.Meta.Valid {
		buf.Write(i.Meta.JSONB.Normalize())
	}
	buf.WriteString(i.Name)
	buf.WriteString(i.Endpoint.String)
	buf.WriteString(string(i.AuthType))
	buf.WriteString(i.ProtocolVersion.String)
	if capabilities, err := json.Marshal(i.Capabilities); err == nil {
		buf.Write(capabilities)
	}
	if i.ServerInfo.Valid {
		buf.Write(i.ServerInfo.JSONB.Normalize())
	}
	buf.WriteString(i.Instructions.String)

	return buf.Bytes()
}

// Returns a copy of the [Integration] row. MCP tools, resources, and prompts
// are stored separately and are not included; use [Integration.Copy] directly
// when that is sufficient.
func (i *Integration) DeepCopy() *Integration {
	return i.Copy()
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
		if err = i.Meta.MarshalFrom(init.GetMeta()); err != nil {
			return err
		}
	}

	if init.Capabilities != nil {
		i.Capabilities = &Capabilities{}

		if init.Capabilities.Completions != nil {
			i.Capabilities.Completions = fields.NullJSONB{
				Valid: true,
				JSONB: fields.JSONB(`{}`),
			}
		}

		if init.Capabilities.Experimental != nil {
			i.Capabilities.Experimental = fields.NullJSONB{
				Valid: true,
				JSONB: fields.JSONB(`{}`),
			}
		}

		if init.Capabilities.Logging != nil {
			i.Capabilities.Logging = fields.NullJSONB{
				Valid: true,
				JSONB: fields.JSONB(`{}`),
			}
		}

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
	i.ProtocolVersion = sql.NullString{Valid: true, String: init.ProtocolVersion}

	if init.ServerInfo != nil {
		if err = i.ServerInfo.MarshalFrom(init.ServerInfo); err != nil {
			return err
		}
	}

	return nil
}

//=============================================================================
// Category
//=============================================================================

// Category is a generic hierarchical grouping row.
type Category struct {
	tidal.BaseModel
	Name        string // Human-readable category name.
	Slug        string // URL-safe category slug.
	Description sql.NullString
	ParentID    ulid.NullULID
}

var (
	_ tidal.Model     = (*Category)(nil)
	_ tidal.Preparer  = (*Category)(nil)
	_ tidal.Validator = (*Category)(nil)
)

var categoryFields = [7]string{
	"id",
	"name",
	"slug",
	"description",
	"parent_id",
	"created",
	"modified",
}

func (c *Category) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&c.ID,
		&c.Name,
		&c.Slug,
		&c.Description,
		&c.ParentID,
		&c.Created,
		&c.Modified,
	)
}

func (c *Category) Fields(_ tidal.Operation) []string {
	return categoryFields[:]
}

func (c *Category) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: c.Name},
			{Name: "slug", Value: c.Slug},
			{Name: "description", Value: c.Description},
			{Name: "parent_id", Value: c.ParentID},
			{Name: "modified", Value: c.Modified},
			{Name: "id", Value: c.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: c.ID},
			{Name: "name", Value: c.Name},
			{Name: "slug", Value: c.Slug},
			{Name: "description", Value: c.Description},
			{Name: "parent_id", Value: c.ParentID},
			{Name: "created", Value: c.Created},
			{Name: "modified", Value: c.Modified},
		}
	}
}

func (c *Category) Prepare(op tidal.Operation) {
	c.BaseModel.Prepare(op)
	if c.Slug == "" && c.Name != "" {
		c.Slug = slugify.Slugify(c.Name)
	}
}

func (c *Category) Validate(op tidal.Operation) (err error) {
	if err = c.BaseModel.Validate(op); err != nil {
		return err
	}

	return joinValidation(err,
		requireSlugWhenName(c.Name, c.Slug),
		requireNonEmpty(c.Name),
		requireNonEmpty(c.Slug),
		requireMaxLength(c.Name, maxVarchar256),
		requireMaxLength(c.Slug, maxVarchar256),
	)
}

//=============================================================================
// IntegrationCategory
//=============================================================================

// IntegrationCategory is an association between integrations and categories.
type IntegrationCategory struct {
	IntegrationID ulid.ULID
	CategoryID    ulid.ULID
	Created       time.Time
}

var (
	_ tidal.Model    = (*IntegrationCategory)(nil)
	_ tidal.Preparer = (*IntegrationCategory)(nil)
)

var integrationCategoryFields = [3]string{
	"integration_id",
	"category_id",
	"created",
}

func (a *IntegrationCategory) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&a.IntegrationID,
		&a.CategoryID,
		&a.Created,
	)
}

func (a *IntegrationCategory) Fields(_ tidal.Operation) []string {
	return integrationCategoryFields[:]
}

func (a *IntegrationCategory) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "integration_id", Value: a.IntegrationID},
		{Name: "category_id", Value: a.CategoryID},
		{Name: "created", Value: a.Created},
	}
}

func (a *IntegrationCategory) Prepare(op tidal.Operation) {
	if op == tidal.Create && a.Created.IsZero() {
		a.Created = time.Now().UTC()
	}
}

//=============================================================================
// Capabilities
//=============================================================================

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

func (c *Capabilities) Scan(src any) error {
	var j fields.JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(c)
}

func (c Capabilities) Value() (driver.Value, error) {
	var j fields.JSONB
	if err := j.MarshalFrom(c); err != nil {
		return nil, err
	}
	return j.Value()
}

// Returns a deep copy of the [Capabilities].
func (c *Capabilities) DeepCopy() *Capabilities {
	if c == nil {
		return nil
	}

	out := &Capabilities{}

	if c.Completions.Valid {
		out.Completions = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), c.Completions.JSONB...),
		}
	}
	if c.Experimental.Valid {
		out.Experimental = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), c.Experimental.JSONB...),
		}
	}
	if c.Logging.Valid {
		out.Logging = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), c.Logging.JSONB...),
		}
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
