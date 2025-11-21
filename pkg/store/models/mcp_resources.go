package models

import (
	"database/sql/driver"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

type MCPResource struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Description   string
	MimeType      string
	Name          string
	Size          int64
	Title         string
	URI           string
	Annotations   *Annotations
	integration   *Integration
}

type Annotations struct {
	Audience     []Role
	LastModified string
	Priority     float64
}

// The sender or recipient of messages or data. It can include multiple entries (ex. []Role{"user", "assistant"}).
type Role string

type MCPResourcePage struct {
	Page
	Resources []*MCPResource
}

var _ Model = (*MCPResource)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (a *Annotations) Scan(src any) error {
	var j JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(a)
}

func (a Annotations) Value() (driver.Value, error) {
	var j JSONB
	if err := j.MarshalFrom(a); err != nil {
		return nil, err
	}
	return j.Value()
}

func (r *MCPResource) Scan(scanner Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.IntegrationID,
		&r.Meta,
		&r.Description,
		&r.MimeType,
		&r.Name,
		&r.Size,
		&r.Title,
		&r.URI,
		&r.Annotations,
		&r.Created,
		&r.Modified,
	)
}

func (r *MCPResource) Params() []any {
	return []any{
		r.ID,
		r.IntegrationID,
		r.Meta,
		r.Description,
		r.MimeType,
		r.Name,
		r.Size,
		r.Title,
		r.URI,
		r.Annotations,
		r.Created,
		r.Modified,
	}
}

func (r *MCPResource) UpdateParams() []any {
	return []any{
		r.Meta,
		r.Description,
		r.MimeType,
		r.Name,
		r.Size,
		r.Title,
		r.URI,
		r.Annotations,
		r.Modified,
		r.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

func (r *MCPResource) SetIntegration(integration *Integration) {
	r.IntegrationID = integration.ID
}

func (r *MCPResource) Integration() (*Integration, error) {
	if r.IntegrationID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return r.integration, nil
}
