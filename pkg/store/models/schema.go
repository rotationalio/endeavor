package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"hash"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Schema is a persisted input/output schema row.
type Schema struct {
	tidal.BaseModel
	Name        string
	Slug        string
	Description sql.NullString
	Strict      sql.NullBool
	MimeType    string
	Version     string
	URI         sql.NullString
	Data        sql.NullString
}

var (
	_ tidal.Model     = (*Schema)(nil)
	_ tidal.Preparer  = (*Schema)(nil)
	_ tidal.Validator = (*Schema)(nil)
)

var schemaFields = [11]string{
	"id",
	"name",
	"slug",
	"description",
	"strict",
	"mime_type",
	"version",
	"uri",
	"data",
	"created",
	"modified",
}

func (s *Schema) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&s.ID,
		&s.Name,
		&s.Slug,
		&s.Description,
		&s.Strict,
		&s.MimeType,
		&s.Version,
		&s.URI,
		&s.Data,
		&s.Created,
		&s.Modified,
	)
}

func (s *Schema) Fields(_ tidal.Operation) []string {
	return schemaFields[:]
}

func (s *Schema) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: s.Name},
			{Name: "slug", Value: s.Slug},
			{Name: "description", Value: s.Description},
			{Name: "strict", Value: s.Strict},
			{Name: "mime_type", Value: s.MimeType},
			{Name: "version", Value: s.Version},
			{Name: "uri", Value: s.URI},
			{Name: "data", Value: s.Data},
			{Name: "modified", Value: s.Modified},
			{Name: "id", Value: s.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: s.ID},
			{Name: "name", Value: s.Name},
			{Name: "slug", Value: s.Slug},
			{Name: "description", Value: s.Description},
			{Name: "strict", Value: s.Strict},
			{Name: "mime_type", Value: s.MimeType},
			{Name: "version", Value: s.Version},
			{Name: "uri", Value: s.URI},
			{Name: "data", Value: s.Data},
			{Name: "created", Value: s.Created},
			{Name: "modified", Value: s.Modified},
		}
	}
}

func (s *Schema) Prepare(op tidal.Operation) {
	s.BaseModel.Prepare(op)
	if s.Slug == "" && s.Name != "" {
		s.Slug = slugify.Slugify(s.Name)
	}
}

func (s *Schema) Validate(op tidal.Operation) (err error) {
	if err = s.BaseModel.Validate(op); err != nil {
		return err
	}

	return joinValidation(err,
		requireSlugWhenName(s.Name, s.Slug),
		requireNonEmpty(s.Name),
		requireNonEmpty(s.Slug),
		requireNonEmpty(s.MimeType),
		requireNonEmpty(s.Version),
		requireMaxLength(s.Name, maxVarchar256),
		requireMaxLength(s.Slug, maxVarchar256),
		requireMaxLength(s.MimeType, maxVarchar256),
		requireMaxLength(s.Version, maxVarchar64),
		requireNullStringMaxLength(s.URI, maxVarchar2000),
	)
}

// Normalize trims schema metadata and data fields before comparison or
// persistence.
func (s *Schema) Normalize() {
	if s == nil {
		return
	}

	s.Name = strings.TrimSpace(s.Name)
	s.Slug = strings.TrimSpace(s.Slug)
	s.Description.String = strings.TrimSpace(s.Description.String)
	s.MimeType = strings.TrimSpace(s.MimeType)
	s.Version = strings.TrimSpace(s.Version)
	s.URI.String = strings.TrimSpace(s.URI.String)
	s.Data.String = strings.TrimSpace(s.Data.String)
}

// NormalizeJSON normalizes the schema data when it contains JSON.
func (s *Schema) NormalizeJSON() {
	if s == nil || !s.Data.Valid || s.Data.String == "" {
		return
	}
	s.Data.String = string(fields.JSONB([]byte(s.Data.String)).Normalize())
}

// SetJSONData marshals and normalizes a JSON-compatible schema payload.
func (s *Schema) SetJSONData(payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	s.Data = sql.NullString{Valid: true, String: string(data)}
	s.Normalize()
	s.NormalizeJSON()
	return nil
}

// Horizon returns a horizon schema object.
func (s *Schema) Horizon() *horizon.Schema {
	out := &horizon.Schema{
		Name:        s.Name,
		Description: s.Description.String,
		Strict:      s.Strict.Bool,
		MimeType:    media.Type(s.MimeType),
		URI:         s.URI.String,
		Data:        s.Data.String,
	}

	if s.Version != "" {
		out.Version, _ = semver.Parse(s.Version)
	}

	return out
}

// Hash returns a stable hash of the persisted schema data, excluding storage
// identity and timestamps.
func (s *Schema) Hash() hash.Hash {
	h := sha256.New()
	h.Write(s.HashDataBytes())
	return h
}

// HashDataBytes returns the schema fields that describe its content.
func (s *Schema) HashDataBytes() []byte {
	var buf bytes.Buffer
	buf.WriteString(s.Name)
	buf.WriteString(s.Slug)
	if s.Description.Valid {
		buf.WriteString(s.Description.String)
	}
	if s.Strict.Valid {
		if s.Strict.Bool {
			buf.WriteByte(1)
		} else {
			buf.WriteByte(0)
		}
	}
	buf.WriteString(s.MimeType)
	buf.WriteString(s.Version)
	if s.URI.Valid {
		buf.WriteString(s.URI.String)
	}
	if s.Data.Valid {
		buf.WriteString(s.Data.String)
	}
	return buf.Bytes()
}

// Compare provides a stable total ordering over all persisted Schema fields.
func (s *Schema) Compare(other *Schema) int {
	if s == nil || other == nil {
		if s == other {
			return 0
		}
		if s == nil {
			return -1
		}
		return 1
	}

	if c := s.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(s.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(s.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(s.Description, other.Description); c != 0 {
		return c
	}
	if s.Strict.Valid != other.Strict.Valid {
		if s.Strict.Valid {
			return 1
		}
		return -1
	}
	if s.Strict.Valid {
		switch {
		case s.Strict.Bool && !other.Strict.Bool:
			return 1
		case !s.Strict.Bool && other.Strict.Bool:
			return -1
		}
	}
	if c := strings.Compare(s.MimeType, other.MimeType); c != 0 {
		return c
	}
	if c := strings.Compare(s.Version, other.Version); c != 0 {
		return c
	}
	if c := CompareNullString(s.URI, other.URI); c != 0 {
		return c
	}
	if c := CompareNullString(s.Data, other.Data); c != 0 {
		return c
	}
	if c := s.Created.Compare(other.Created); c != 0 {
		return c
	}
	return s.Modified.Compare(other.Modified)
}

// Equal reports whether two Schema values are field-for-field identical.
func (s *Schema) Equal(other *Schema) bool {
	if s == nil || other == nil {
		return s == other
	}
	return s.Compare(other) == 0
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (s *Schema) Resource() resource.Resource {
	return resource.Schema
}

func (s *Schema) Identifiers() []sql.NamedArg {
	if !s.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: s.ID},
		}
	}
	if s.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: s.Slug},
		}
	}
	// Store should return an error if no identifier is provided.
	return nil
}

func (s *Schema) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		s.ID = id
	case string:
		s.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
