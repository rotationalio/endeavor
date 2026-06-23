package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"hash"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type MCPResource struct {
	tidal.BaseModel
	IntegrationID ulid.ULID
	Meta          fields.NullJSONB
	Description   sql.NullString
	MimeType      string
	Name          string
	Title         string
	Size          int64
	URI           string
	Annotations   *ResourceAnnotations

	// Associations
	Integration *Integration // The integration the resource belongs to
}

type ResourceAnnotation struct {
	Audience     []Role
	LastModified string
	Priority     float64
}

type Role string

type ResourceAnnotations []*ResourceAnnotation

var _ tidal.Model = (*MCPResource)(nil)

//===========================================================================
// Database Methods
//===========================================================================

var mcpResourceFields = [12]string{
	"id",
	"integration_id",
	"meta",
	"description",
	"mime_type",
	"name",
	"title",
	"size",
	"uri",
	"annotations",
	"created",
	"modified",
}

func (r *MCPResource) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&r.ID,
		&r.IntegrationID,
		&r.Meta,
		&r.Description,
		&r.MimeType,
		&r.Name,
		&r.Title,
		&r.Size,
		&r.URI,
		&r.Annotations,
		&r.Created,
		&r.Modified,
	)
}

func (r *MCPResource) Fields(_ tidal.Operation) []string {
	return mcpResourceFields[:]
}

func (r *MCPResource) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "meta", Value: r.Meta},
			{Name: "description", Value: r.Description},
			{Name: "mime_type", Value: r.MimeType},
			{Name: "name", Value: r.Name},
			{Name: "title", Value: r.Title},
			{Name: "size", Value: r.Size},
			{Name: "uri", Value: r.URI},
			{Name: "annotations", Value: r.Annotations},
			{Name: "modified", Value: r.Modified},
			{Name: "id", Value: r.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: r.ID},
			{Name: "integration_id", Value: r.IntegrationID},
			{Name: "meta", Value: r.Meta},
			{Name: "description", Value: r.Description},
			{Name: "mime_type", Value: r.MimeType},
			{Name: "name", Value: r.Name},
			{Name: "title", Value: r.Title},
			{Name: "size", Value: r.Size},
			{Name: "uri", Value: r.URI},
			{Name: "annotations", Value: r.Annotations},
			{Name: "created", Value: r.Created},
			{Name: "modified", Value: r.Modified},
		}
	}
}

func (a *ResourceAnnotations) Scan(src any) error {
	var j fields.JSONB
	if err := j.Scan(src); err != nil {
		return err
	}
	return j.UnmarshalTo(a)
}

func (a ResourceAnnotations) Value() (driver.Value, error) {
	var j fields.JSONB
	if err := j.MarshalFrom(a); err != nil {
		return nil, err
	}
	return j.Value()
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
	// We need to prepare the [MCPResource.Size] field
	sizeBytes := make([]byte, 8)
	sizeBytes = binary.LittleEndian.AppendUint64(sizeBytes, uint64(r.Size))

	// Not including the BaseModel or IntegrationID fields
	var buf bytes.Buffer
	if r.Meta.Valid {
		buf.Write(r.Meta.JSONB.Normalize())
	}
	if r.Description.Valid {
		buf.WriteString(r.Description.String)
	}
	buf.WriteString(r.Name)
	buf.WriteString(r.Title)
	buf.WriteString(r.MimeType)
	buf.Write(sizeBytes)
	buf.WriteString(r.URI)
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

	if r.Meta.Valid {
		out.Meta = fields.NullJSONB{
			Valid: true,
			JSONB: append(fields.JSONB(nil), r.Meta.JSONB...),
		}
	}

	if r.Annotations != nil {
		annotations := make(ResourceAnnotations, 0, len(*r.Annotations))
		for _, annotation := range *r.Annotations {
			if annotation == nil {
				continue
			}
			cp := *annotation
			if len(annotation.Audience) > 0 {
				cp.Audience = append([]Role(nil), annotation.Audience...)
			}
			annotations = append(annotations, &cp)
		}
		out.Annotations = &annotations
	}

	return out
}
