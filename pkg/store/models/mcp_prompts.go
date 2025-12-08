package models

import (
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
	// Not hashing the BaseModel or IntegrationID fields

	h := sha256.New()

	h.Write(p.Meta)
	h.Write([]byte(p.Description))
	h.Write([]byte(p.Name))
	h.Write([]byte(p.Title))
	if annotations, err := json.Marshal(p.Arguments); err == nil {
		h.Write(annotations)
	}

	return h
}
