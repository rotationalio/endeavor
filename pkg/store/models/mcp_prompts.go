package models

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"hash"
	"strings"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type MCPPrompt struct {
	tidal.BaseModel
	IntegrationID ulid.ULID
	Meta          fields.NullJSONB
	Name          string
	Title         string
	Description   sql.NullString
	Arguments     *Arguments

	// Associations
	Integration *Integration // The integration the prompt belongs to
}

// NOTE: if any fields are added or removed, the MarshalJSON and HashDataBytes methods
// must be updated to reflect the changes.
type Argument struct {
	Description string
	Name        string
	Required    bool
	Title       string
}

type Arguments []*Argument

var _ tidal.Model = (*MCPPrompt)(nil)

//===========================================================================
// Database Methods
//===========================================================================

var mcpPromptFields = [9]string{
	"id",
	"integration_id",
	"meta",
	"name",
	"title",
	"description",
	"arguments",
	"created",
	"modified",
}

func (m *MCPPrompt) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.IntegrationID,
		&m.Meta,
		&m.Name,
		&m.Title,
		&m.Description,
		&m.Arguments,
		&m.Created,
		&m.Modified,
	)
}

func (m *MCPPrompt) Fields(_ tidal.Operation) []string {
	return mcpPromptFields[:]
}

func (m *MCPPrompt) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "meta", Value: m.Meta},
			{Name: "name", Value: m.Name},
			{Name: "title", Value: m.Title},
			{Name: "description", Value: m.Description},
			{Name: "arguments", Value: m.Arguments},
			{Name: "modified", Value: m.Modified},
			{Name: "id", Value: m.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "integration_id", Value: m.IntegrationID},
			{Name: "meta", Value: m.Meta},
			{Name: "name", Value: m.Name},
			{Name: "title", Value: m.Title},
			{Name: "description", Value: m.Description},
			{Name: "arguments", Value: m.Arguments},
			{Name: "created", Value: m.Created},
			{Name: "modified", Value: m.Modified},
		}
	}
}

func (a *Arguments) Scan(src any) error {
	var j fields.JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(a)
}

func (a Arguments) Value() (driver.Value, error) {
	var j fields.JSONB
	if err := j.MarshalFrom(a); err != nil {
		return nil, err
	}
	return j.Value()
}

//===========================================================================
// Hashing
//===========================================================================

// Returns an SHA256 hash for the [MCPPrompt] suitable for comparing two
// instances' data.
func (p *MCPPrompt) Hash() hash.Hash {
	h := sha256.New()
	h.Write(p.HashDataBytes())
	return h
}

// Returns a byte slice of the relevant data for hashing this [MCPPrompt].
func (p *MCPPrompt) HashDataBytes() []byte {
	var buf bytes.Buffer
	if p.Meta.Valid {
		buf.Write(p.Meta.JSONB.Normalize())
	}

	if p.Description.Valid {
		buf.WriteString(p.Description.String)
	}

	buf.WriteString(p.Name)
	buf.WriteString(p.Title)

	// Note that p.Arguments.MarshalJSON normalizes the JSON.
	json.NewEncoder(&buf).Encode(p.Arguments)
	return buf.Bytes()
}

// Return a normalized JSON encoding of the arguments with the keys in sorted order.
func (a *Argument) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{
		"description": a.Description,
		"name":        a.Name,
		"required":    a.Required,
		"title":       a.Title,
	})
}

//===========================================================================
// Copies
//===========================================================================

// Returns a deep copy of the [MCPPrompt]. Does not associate it with its
// [Integration].
func (r *MCPPrompt) DeepCopy() *MCPPrompt {
	out := &MCPPrompt{
		BaseModel:     r.BaseModel,
		IntegrationID: r.IntegrationID,
		Name:          r.Name,
		Title:         r.Title,
		Description:   r.Description,
	}
	if r.Meta.Valid {
		out.Meta = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), r.Meta.JSONB...),
		}
	}
	if r.Arguments != nil {
		args := make(Arguments, len(*r.Arguments))
		for i, arg := range *r.Arguments {
			if arg != nil {
				cp := *arg
				args[i] = &cp
			}
		}
		out.Arguments = &args
	}

	return out
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Compare provides a stable total ordering over all Argument fields.
func (a *Argument) Compare(other *Argument) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}

	if c := strings.Compare(a.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(a.Title, other.Title); c != 0 {
		return c
	}
	if c := strings.Compare(a.Description, other.Description); c != 0 {
		return c
	}
	switch {
	case a.Required && !other.Required:
		return 1
	case !a.Required && other.Required:
		return -1
	default:
		return 0
	}
}

// Equal reports whether two Argument values are field-for-field identical.
func (a *Argument) Equal(other *Argument) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.Compare(other) == 0
}

// Compare provides a stable lexicographic total ordering over Arguments entries.
func (a *Arguments) Compare(other *Arguments) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}

	an, bn := len(*a), len(*other)

	limit := min(bn, an)
	for i := range limit {
		av := (*a)[i]
		bv := (*other)[i]
		if av == nil || bv == nil {
			switch {
			case av == nil && bv == nil:
				continue
			case av == nil:
				return -1
			default:
				return 1
			}
		}
		if c := av.Compare(bv); c != 0 {
			return c
		}
	}
	return cmp.Compare(an, bn)
}

// Equal reports whether two Arguments slices are element-for-element identical.
func (a *Arguments) Equal(other *Arguments) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted MCPPrompt fields.
func (m *MCPPrompt) Compare(other *MCPPrompt) int {
	if m == nil || other == nil {
		if m == other {
			return 0
		}
		if m == nil {
			return -1
		}
		return 1
	}

	if c := m.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := m.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.Meta, other.Meta); c != 0 {
		return c
	}
	if c := strings.Compare(m.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(m.Title, other.Title); c != 0 {
		return c
	}
	if c := CompareNullString(m.Description, other.Description); c != 0 {
		return c
	}
	if c := m.Arguments.Compare(other.Arguments); c != 0 {
		return c
	}
	if c := m.Created.Compare(other.Created); c != 0 {
		return c
	}
	return m.Modified.Compare(other.Modified)
}

// Equal reports whether two MCPPrompt values are field-for-field identical,
// excluding in-memory association fields.
func (m *MCPPrompt) Equal(other *MCPPrompt) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.BaseModel.Equal(other.BaseModel) &&
		m.IntegrationID == other.IntegrationID &&
		m.Meta.Equal(other.Meta) &&
		m.Name == other.Name &&
		m.Title == other.Title &&
		m.Description == other.Description &&
		m.Arguments.Equal(other.Arguments)
}
