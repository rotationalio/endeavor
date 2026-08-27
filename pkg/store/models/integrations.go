package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"hash"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Integration
//=============================================================================

// Integration is a persisted external capability provider.
type Integration struct {
	tidal.BaseModel
	Meta     fields.NullJSONB
	Name     string
	Endpoint sql.NullString
	AuthType auth.Type
	// Deprecated: OAuth credentials are persisted through oauth_clients,
	// oauth_grants, and Coffer. This legacy column is retained for database
	// compatibility and must remain null.
	// TODO: Can be removed after we're sure we aren't using it anymore.
	Credentials     ulid.NullULID
	ProtocolVersion sql.NullString
	Capabilities    *Capabilities
	ServerInfo      fields.NullJSONB
	Instructions    sql.NullString
	Status          types.Status
	LastRefresh     fields.Timestamp
	// For integration usage, Invocations, Errors, and Latency represent tool
	// calls, tool-call errors, and tool-call latency; token, API cost, and
	// energy fields are unused.
	UsageID ulid.NullULID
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
	// Keep scanning the deprecated column so older databases remain readable,
	// but never hydrate the legacy credential reference into the model.
	// TODO: Can be removed after we're sure we aren't using it anymore.
	var legacyCredentials ulid.NullULID
	return scanner.Scan(
		&i.ID,
		&i.Meta,
		&i.Name,
		&i.Endpoint,
		&i.AuthType,
		&legacyCredentials,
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

	// Deprecated field should always be null.
	// TODO: Can be removed after we're sure we aren't using it anymore.
	i.Credentials = ulid.NullULID{}

	if op == tidal.Create && i.Status == types.StatusUnknown {
		i.Status = types.StatusPending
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

// MCPDiscovery is the protocol metadata acquired during one server discovery.
// It intentionally uses ordinary Go values so persistence is independent of
// the MCP SDK's transport and compatibility result types.
type MCPDiscovery struct {
	ProtocolVersion string
	Metadata        map[string]any
	ServerInfo      map[string]any
	Capabilities    *MCPServerCapabilities
	Instructions    string
}

// MCPServerCapabilities describes the server features Endeavor persists from
// an MCP discovery response.
type MCPServerCapabilities struct {
	Completions  bool
	Experimental bool
	Prompts      *PromptCapability
	Resources    *ResourceCapability
	Tools        *ToolCapability
}

// CopyFromDiscovery returns a copy of the integration updated from a protocol
// discovery snapshot.
func (i *Integration) CopyFromDiscovery(discovery *MCPDiscovery) (copy *Integration, err error) {
	copy = i.Copy()
	if err = copy.UpdateFromDiscovery(discovery); err != nil {
		return nil, err
	}
	return copy, nil
}

// UpdateFromDiscovery updates the integration from an authoritative protocol
// discovery snapshot.
func (i *Integration) UpdateFromDiscovery(discovery *MCPDiscovery) (err error) {
	if discovery == nil {
		return errors.New("MCP discovery result is required")
	}
	i.LastRefresh = fields.TimeNow()

	// Discovery is an authoritative snapshot. Clear optional protocol fields
	// before populating them so a server that removes a capability or metadata
	// value does not leave stale data in the integration record.
	i.Meta = fields.NullJSONB{}
	i.Capabilities = nil
	i.ServerInfo = fields.NullJSONB{}

	if discovery.Metadata != nil {
		if err = i.Meta.MarshalFrom(discovery.Metadata); err != nil {
			return err
		}
	}

	if discovery.Capabilities != nil {
		i.Capabilities = &Capabilities{}

		if discovery.Capabilities.Completions {
			i.Capabilities.Completions = fields.NullJSONB{
				Valid: true,
				JSONB: fields.JSONB(`{}`),
			}
		}

		if discovery.Capabilities.Experimental {
			i.Capabilities.Experimental = fields.NullJSONB{
				Valid: true,
				JSONB: fields.JSONB(`{}`),
			}
		}

		if discovery.Capabilities.Prompts != nil {
			i.Capabilities.Prompts = discovery.Capabilities.Prompts
		}
		if discovery.Capabilities.Resources != nil {
			i.Capabilities.Resources = discovery.Capabilities.Resources
		}
		if discovery.Capabilities.Tools != nil {
			i.Capabilities.Tools = discovery.Capabilities.Tools
		}
	}

	i.Instructions = sql.NullString{Valid: true, String: discovery.Instructions}
	i.ProtocolVersion = sql.NullString{Valid: true, String: discovery.ProtocolVersion}

	if discovery.ServerInfo != nil {
		if err = i.ServerInfo.MarshalFrom(discovery.ServerInfo); err != nil {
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
	Created       fields.Timestamp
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
		a.Created = fields.TimeNow()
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

//=============================================================================
// Equality and Comparison
//=============================================================================

// Compare provides a stable total ordering over PromptCapability fields.
func (c *PromptCapability) Compare(other *PromptCapability) int {
	if c == nil || other == nil {
		if c == other {
			return 0
		}
		if c == nil {
			return -1
		}
		return 1
	}
	return CompareBool(c.ListChanged, other.ListChanged)
}

// Equal reports whether two PromptCapability values are field-for-field identical.
func (c *PromptCapability) Equal(other *PromptCapability) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.ListChanged == other.ListChanged
}

// Compare provides a stable total ordering over ResourceCapability fields.
func (c *ResourceCapability) Compare(other *ResourceCapability) int {
	if c == nil || other == nil {
		if c == other {
			return 0
		}
		if c == nil {
			return -1
		}
		return 1
	}
	if c0 := CompareBool(c.ListChanged, other.ListChanged); c0 != 0 {
		return c0
	}
	return CompareBool(c.Subscribe, other.Subscribe)
}

// Equal reports whether two ResourceCapability values are field-for-field identical.
func (c *ResourceCapability) Equal(other *ResourceCapability) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.ListChanged == other.ListChanged && c.Subscribe == other.Subscribe
}

// Compare provides a stable total ordering over ToolCapability fields.
func (c *ToolCapability) Compare(other *ToolCapability) int {
	if c == nil || other == nil {
		if c == other {
			return 0
		}
		if c == nil {
			return -1
		}
		return 1
	}
	return CompareBool(c.ListChanged, other.ListChanged)
}

// Equal reports whether two ToolCapability values are field-for-field identical.
func (c *ToolCapability) Equal(other *ToolCapability) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.ListChanged == other.ListChanged
}

// Compare provides a stable total ordering over all Capabilities fields.
func (c *Capabilities) Compare(other *Capabilities) int {
	if c == nil || other == nil {
		if c == other {
			return 0
		}
		if c == nil {
			return -1
		}
		return 1
	}
	if c0 := CompareNullJSONB(c.Completions, other.Completions); c0 != 0 {
		return c0
	}
	if c0 := CompareNullJSONB(c.Experimental, other.Experimental); c0 != 0 {
		return c0
	}
	if c0 := CompareNullJSONB(c.Logging, other.Logging); c0 != 0 {
		return c0
	}
	if c0 := c.Prompts.Compare(other.Prompts); c0 != 0 {
		return c0
	}
	if c0 := c.Resources.Compare(other.Resources); c0 != 0 {
		return c0
	}
	return c.Tools.Compare(other.Tools)
}

// Equal reports whether two Capabilities values are field-for-field identical.
func (c *Capabilities) Equal(other *Capabilities) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.Completions.Equal(other.Completions) &&
		c.Experimental.Equal(other.Experimental) &&
		c.Logging.Equal(other.Logging) &&
		c.Prompts.Equal(other.Prompts) &&
		c.Resources.Equal(other.Resources) &&
		c.Tools.Equal(other.Tools)
}

// Compare provides a stable total ordering over all persisted Category fields.
func (c *Category) Compare(other *Category) int {
	if c == nil || other == nil {
		if c == other {
			return 0
		}
		if c == nil {
			return -1
		}
		return 1
	}

	if c0 := c.BaseModel.Compare(other.BaseModel); c0 != 0 {
		return c0
	}
	if c0 := strings.Compare(c.Name, other.Name); c0 != 0 {
		return c0
	}
	if c0 := strings.Compare(c.Slug, other.Slug); c0 != 0 {
		return c0
	}
	if c0 := CompareNullString(c.Description, other.Description); c0 != 0 {
		return c0
	}
	if c0 := CompareNullULID(c.ParentID, other.ParentID); c0 != 0 {
		return c0
	}
	if c0 := c.Created.Compare(other.Created); c0 != 0 {
		return c0
	}
	return c.Modified.Compare(other.Modified)
}

// Equal reports whether two Category values are field-for-field identical.
func (c *Category) Equal(other *Category) bool {
	if c == nil || other == nil {
		return c == other
	}
	return c.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted IntegrationCategory fields.
func (a *IntegrationCategory) Compare(other *IntegrationCategory) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}

	if c := a.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	if c := a.CategoryID.Compare(other.CategoryID); c != 0 {
		return c
	}
	return a.Created.Compare(other.Created)
}

// Equal reports whether two IntegrationCategory values are field-for-field identical.
func (a *IntegrationCategory) Equal(other *IntegrationCategory) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted Integration fields.
func (i *Integration) Compare(other *Integration) int {
	if i == nil || other == nil {
		if i == other {
			return 0
		}
		if i == nil {
			return -1
		}
		return 1
	}
	if c := i.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareNullJSONB(i.Meta, other.Meta); c != 0 {
		return c
	}
	if c := strings.Compare(i.Name, other.Name); c != 0 {
		return c
	}
	if c := CompareNullString(i.Endpoint, other.Endpoint); c != 0 {
		return c
	}
	if c := CompareInt64(int64(i.AuthType), int64(other.AuthType)); c != 0 {
		return c
	}
	if c := CompareNullULID(i.Credentials, other.Credentials); c != 0 {
		return c
	}
	if c := CompareNullString(i.ProtocolVersion, other.ProtocolVersion); c != 0 {
		return c
	}
	if c := i.Capabilities.Compare(other.Capabilities); c != 0 {
		return c
	}
	if c := CompareNullJSONB(i.ServerInfo, other.ServerInfo); c != 0 {
		return c
	}
	if c := CompareNullString(i.Instructions, other.Instructions); c != 0 {
		return c
	}
	if c := CompareInt64(int64(i.Status), int64(other.Status)); c != 0 {
		return c
	}
	if c := i.LastRefresh.Compare(other.LastRefresh); c != 0 {
		return c
	}
	if c := CompareNullULID(i.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := i.Created.Compare(other.Created); c != 0 {
		return c
	}
	return i.Modified.Compare(other.Modified)
}

// Equal reports whether two Integration values are field-for-field identical,
// excluding in-memory association fields.
func (i *Integration) Equal(other *Integration) bool {
	if i == nil || other == nil {
		return i == other
	}
	return i.BaseModel.Equal(other.BaseModel) &&
		i.Name == other.Name &&
		i.Endpoint == other.Endpoint &&
		i.AuthType == other.AuthType &&
		i.ProtocolVersion == other.ProtocolVersion &&
		i.Instructions == other.Instructions &&
		i.Status == other.Status &&
		CompareNullULID(i.Credentials, other.Credentials) == 0 &&
		CompareNullULID(i.UsageID, other.UsageID) == 0 &&
		i.LastRefresh.Equal(other.LastRefresh) &&
		i.Meta.Equal(other.Meta) &&
		i.ServerInfo.Equal(other.ServerInfo) &&
		i.Capabilities.Equal(other.Capabilities)
}

//============================================================================
// Resource
//============================================================================

func (i *Integration) Resource() resource.Resource {
	return resource.Integration
}
