package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"hash"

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
	if argBytes, err := json.Marshal(p.Arguments); err == nil {
		buf.Write(JSONBytesForHash(argBytes))
	}

	return buf.Bytes()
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
		args := make(Arguments, 0, len(*r.Arguments))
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
