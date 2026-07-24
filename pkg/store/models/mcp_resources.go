package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"hash"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type MCPResource struct {
	tidal.BaseModel
	IntegrationID ulid.ULID
	Meta          fields.NullJSONB
	Description   sql.NullString
	MimeType      media.Type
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

var (
	_ tidal.Model     = (*MCPResource)(nil)
	_ tidal.Validator = (*MCPResource)(nil)
)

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

func (r *MCPResource) Validate(_ tidal.Operation) (err error) {
	if r.Annotations == nil {
		return nil
	}

	for _, annotation := range *r.Annotations {
		if annotation == nil {
			continue
		}
		if check := requireFiniteFloat64(annotation.Priority); check != nil {
			err = errors.Join(err, check)
		}
	}

	return err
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
	buf.WriteString(string(r.MimeType))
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
		annotations := make(ResourceAnnotations, len(*r.Annotations))
		for i, annotation := range *r.Annotations {
			if annotation == nil {
				continue
			}
			cp := *annotation
			if len(annotation.Audience) > 0 {
				cp.Audience = append([]Role(nil), annotation.Audience...)
			}
			annotations[i] = &cp
		}
		out.Annotations = &annotations
	}

	return out
}

//=============================================================================
// Equality
//=============================================================================

// Compare provides a stable total ordering over all ResourceAnnotation fields.
func (a *ResourceAnnotation) Compare(other *ResourceAnnotation) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}
	limit := min(len(other.Audience), len(a.Audience))
	for i := range limit {
		if c := strings.Compare(string(a.Audience[i]), string(other.Audience[i])); c != 0 {
			return c
		}
	}
	if c := CompareInt64(int64(len(a.Audience)), int64(len(other.Audience))); c != 0 {
		return c
	}
	if c := strings.Compare(a.LastModified, other.LastModified); c != 0 {
		return c
	}
	return CompareFloat64(a.Priority, other.Priority)
}

// Equal reports whether two ResourceAnnotation values are field-for-field
// identical (Audience slice is order-sensitive).
func (a *ResourceAnnotation) Equal(other *ResourceAnnotation) bool {
	if a == nil || other == nil {
		return a == other
	}
	if a.Priority != other.Priority || a.LastModified != other.LastModified {
		return false
	}
	if len(a.Audience) != len(other.Audience) {
		return false
	}
	for i := range a.Audience {
		if a.Audience[i] != other.Audience[i] {
			return false
		}
	}
	return true
}

// Compare provides a stable lexicographic total ordering over annotations.
func (a *ResourceAnnotations) Compare(other *ResourceAnnotations) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}
	limit := min(len(*other), len(*a))
	for i := range limit {
		if c := (*a)[i].Compare((*other)[i]); c != 0 {
			return c
		}
	}
	return CompareInt64(int64(len(*a)), int64(len(*other)))
}

// Equal reports whether two ResourceAnnotations slices are element-for-element
// identical (order-sensitive).
func (a *ResourceAnnotations) Equal(other *ResourceAnnotations) bool {
	if a == nil || other == nil {
		return a == other
	}
	if len(*a) != len(*other) {
		return false
	}
	for i := range *a {
		if !(*a)[i].Equal((*other)[i]) {
			return false
		}
	}
	return true
}

// Compare provides a stable total ordering over all persisted MCPResource fields.
func (r *MCPResource) Compare(other *MCPResource) int {
	if r == nil || other == nil {
		if r == other {
			return 0
		}
		if r == nil {
			return -1
		}
		return 1
	}
	if c := r.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := r.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	if c := CompareNullJSONB(r.Meta, other.Meta); c != 0 {
		return c
	}
	if c := CompareNullString(r.Description, other.Description); c != 0 {
		return c
	}
	if c := media.Compare(r.MimeType, other.MimeType); c != 0 {
		return c
	}
	if c := strings.Compare(r.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(r.Title, other.Title); c != 0 {
		return c
	}
	if c := CompareInt64(r.Size, other.Size); c != 0 {
		return c
	}
	if c := strings.Compare(r.URI, other.URI); c != 0 {
		return c
	}
	if c := r.Annotations.Compare(other.Annotations); c != 0 {
		return c
	}
	if c := r.Created.Compare(other.Created); c != 0 {
		return c
	}
	return r.Modified.Compare(other.Modified)
}

// Equal reports whether two MCPResource values are field-for-field identical,
// excluding in-memory association fields.
func (r *MCPResource) Equal(other *MCPResource) bool {
	if r == nil || other == nil {
		return r == other
	}
	return r.BaseModel.Equal(other.BaseModel) &&
		r.IntegrationID == other.IntegrationID &&
		r.Description == other.Description &&
		r.MimeType == other.MimeType &&
		r.Name == other.Name &&
		r.Title == other.Title &&
		r.Size == other.Size &&
		r.URI == other.URI &&
		r.Meta.Equal(other.Meta) &&
		r.Annotations.Equal(other.Annotations)
}
