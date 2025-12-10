package models

import (
	"crypto/sha256"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"hash"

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

//===========================================================================
// Hashing
//===========================================================================

// Returns an SHA256 hash for the [MCPResource] suitable for comparing two
// instances' data.
func (r *MCPResource) Hash() hash.Hash {
	// Not hashing the BaseModel or IntegrationID fields

	h := sha256.New()

	h.Write(r.Meta)
	h.Write([]byte(r.Description))
	h.Write([]byte(r.Name))
	h.Write([]byte(r.Title))
	h.Write([]byte(r.MimeType))
	sizeBytes := make([]byte, 8)
	sizeBytes = binary.LittleEndian.AppendUint64(sizeBytes, uint64(r.Size))
	h.Write(sizeBytes)
	h.Write([]byte(r.URI))
	if annotations, err := json.Marshal(r.Annotations); err == nil {
		h.Write(annotations)
	}

	return h
}

//===========================================================================
// Copies
//===========================================================================

// Returns a deep copy of the [MCPResource]. Does not associate it with its
// [Integration].
func (r *MCPResource) DeepCopy() *MCPResource {
	out := &MCPResource{
		BaseModel:     r.BaseModel,
		IntegrationID: r.IntegrationID,
		Description:   r.Description,
		MimeType:      r.MimeType,
		Name:          r.Name,
		Size:          r.Size,
		Title:         r.Title,
		URI:           r.URI,
	}

	if r.Meta != nil {
		out.Meta = append(out.Meta, r.Meta...)
	}

	if r.Annotations != nil {
		out.Annotations = &Annotations{
			LastModified: r.Annotations.LastModified,
			Priority:     r.Annotations.Priority,
		}

		if r.Annotations.Audience != nil {
			out.Annotations.Audience = append(out.Annotations.Audience, r.Annotations.Audience...)
		}
	}

	return out
}
