package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql/driver"
	"encoding/json"
	"hash"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

type MCPPrompt struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Name          string
	Title         string
	Description   string
	Arguments     PromptArguments
	integration   *Integration
}

type PromptArgument struct {
	Description string
	Name        string
	Required    bool
	Title       string
}

type PromptArguments []PromptArgument

type MCPPromptPage struct {
	Page
	Prompts []*MCPPrompt
}

var _ Model = (*MCPPrompt)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (a *PromptArguments) Scan(src any) error {
	var j JSONB
	if err := j.Scan(src); err != nil {
		return err
	}

	return j.UnmarshalTo(a)
}

func (a PromptArguments) Value() (driver.Value, error) {
	var j JSONB
	if err := j.MarshalFrom(a); err != nil {
		return nil, err
	}
	return j.Value()
}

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
		p.Meta,
		p.Name,
		p.Title,
		p.Description,
		p.Arguments,
		p.Modified,
		p.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

func (p *MCPPrompt) SetIntegration(integration *Integration) {
	p.IntegrationID = integration.ID
}

func (p *MCPPrompt) Integration() (*Integration, error) {
	if p.IntegrationID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return p.integration, nil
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
	// JSON must be compacted for any JSONB fields because Postgres (and
	// possibly other databases) will return JSON stored in a JSONB with extra
	// spaces after the colon separating keys and values and after the comma
	// between the key/value pairs. Fallback is to simply use the JSONB as-is.
	var compactMeta *bytes.Buffer
	if err := json.Compact(compactMeta, p.Meta); err != nil {
		compactMeta.Reset()
		compactMeta.Write(p.Meta)
	}

	// Not hashing the BaseModel or IntegrationID fields
	var buf *bytes.Buffer
	buf.Write(compactMeta.Bytes())
	buf.Write([]byte(p.Description))
	buf.Write([]byte(p.Name))
	buf.Write([]byte(p.Title))
	if annotations, err := json.Marshal(p.Arguments); err == nil {
		buf.Write(annotations)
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
	if r.Meta != nil {
		out.Meta = append(out.Meta, r.Meta...)
	}
	if r.Arguments != nil {
		out.Arguments = append(out.Arguments, r.Arguments...)
	}

	return out
}
