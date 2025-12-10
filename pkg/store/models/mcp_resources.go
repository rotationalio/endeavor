package models

import (
	"bytes"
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
	h := sha256.New()
	h.Write(r.HashDataBytes())
	return h
}

// Returns a byte slice of the relevant data for hashing this [MCPResource].
func (r *MCPResource) HashDataBytes() []byte {
	// JSON must be compacted for any JSONB fields because Postgres (and
	// possibly other databases) will return JSON stored in a JSONB with extra
	// spaces after the colon separating keys and values and after the comma
	// between the key/value pairs. Fallback is to simply use the JSONB as-is.
	var compactMeta *bytes.Buffer
	if err := json.Compact(compactMeta, r.Meta); err != nil {
		compactMeta.Reset()
		compactMeta.Write(r.Meta)
	}

	// We need to prepare the [MCPResource.Size] field
	sizeBytes := make([]byte, 8)
	sizeBytes = binary.LittleEndian.AppendUint64(sizeBytes, uint64(r.Size))

	// Not including the BaseModel or IntegrationID fields
	var buf *bytes.Buffer
	buf.Write(compactMeta.Bytes())
	buf.Write([]byte(r.Description))
	buf.Write([]byte(r.Name))
	buf.Write([]byte(r.Title))
	buf.Write([]byte(r.MimeType))
	buf.Write(sizeBytes)
	buf.Write([]byte(r.URI))
	if annotations, err := json.Marshal(r.Annotations); err == nil {
		buf.Write(annotations)
	}

	return buf.Bytes()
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
