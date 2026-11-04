package models

import (
	"bytes"
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

// A file that can be uploaded by the user, mostly for use in LLM contexts.
type Media struct {
	tidal.BaseModel
	Name          string            // File name; defaults to the original 'filename.ext'
	Description   sql.NullString    // Optional description for the file
	URI           string            // Internal blob-store URI; not a public link. Use /v2/media/{id}/download/{filename} to serve the file.
	ThumbsURI     sql.NullString    // Internal blob-store URI for the cached thumbnail; not a public link. Use /v2/media/{id}/thumbnail to serve it.
	ContentType   mime.Type         // MIME type; defaults to 'application/octet-stream'
	Modality      modality.Modality // Modality derived from the content type
	FileSize      int64             // Size of the file in bytes
	Checksum      []byte            // Cryptographic checksum of the file data
	GeneratedBy   sql.NullString    // Optional identifier for the generator; not a foreign key to the models table
	CreatedBy     ulid.NullULID     // ID of the user who created this media (NULL when user is deleted)
	ConvertedFrom ulid.NullULID     // Optional ID of the Media that this Media was converted from
}

var (
	_ tidal.Model    = (*Media)(nil)
	_ tidal.Preparer = (*Media)(nil)
)

//===========================================================================
// Database Methods
//===========================================================================

var mediaFields = [14]string{
	"id",
	"name",
	"description",
	"uri",
	"thumbs_uri",
	"content_type",
	"modality",
	"file_size",
	"checksum",
	"generated_by",
	"created_by",
	"converted_from",
	"created",
	"modified",
}

func (m *Media) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.Name,
		&m.Description,
		&m.URI,
		&m.ThumbsURI,
		&m.ContentType,
		&m.Modality,
		&m.FileSize,
		&m.Checksum,
		&m.GeneratedBy,
		&m.CreatedBy,
		&m.ConvertedFrom,
		&m.Created,
		&m.Modified,
	)
}

func (m *Media) Fields(_ tidal.Operation) []string {
	return mediaFields[:]
}

func (m *Media) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: m.Name},
			{Name: "description", Value: m.Description},
			{Name: "thumbs_uri", Value: m.ThumbsURI},
			{Name: "content_type", Value: m.ContentType},
			{Name: "modality", Value: m.Modality},
			{Name: "generated_by", Value: m.GeneratedBy},
			{Name: "modified", Value: m.Modified},
			{Name: "id", Value: m.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "name", Value: m.Name},
			{Name: "description", Value: m.Description},
			{Name: "uri", Value: m.URI},
			{Name: "thumbs_uri", Value: m.ThumbsURI},
			{Name: "content_type", Value: m.ContentType},
			{Name: "modality", Value: m.Modality},
			{Name: "file_size", Value: m.FileSize},
			{Name: "checksum", Value: m.Checksum},
			{Name: "generated_by", Value: m.GeneratedBy},
			{Name: "created_by", Value: m.CreatedBy},
			{Name: "converted_from", Value: m.ConvertedFrom},
			{Name: "created", Value: m.Created},
			{Name: "modified", Value: m.Modified},
		}
	}
}

func (m *Media) Prepare(op tidal.Operation) {
	m.BaseModel.Prepare(op)

	if op == tidal.Create {
		if strings.TrimSpace(m.Name) == "" {
			m.Name = strings.ToLower(m.ID.String()) + ".bin"
		}
		if m.ContentType == "" {
			m.ContentType = mime.ApplicationOctetStream
		}
	}
}

//===========================================================================
// Data Methods
//===========================================================================

// Compare provides a stable total ordering over all persisted Media fields.
func (m *Media) Compare(other *Media) int {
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
	if c := strings.Compare(m.Name, other.Name); c != 0 {
		return c
	}
	if c := CompareNullString(m.Description, other.Description); c != 0 {
		return c
	}
	if c := strings.Compare(m.URI, other.URI); c != 0 {
		return c
	}
	if c := CompareNullString(m.ThumbsURI, other.ThumbsURI); c != 0 {
		return c
	}
	if c := mime.Compare(m.ContentType, other.ContentType); c != 0 {
		return c
	}
	if c := CompareInt64(int64(m.Modality), int64(other.Modality)); c != 0 {
		return c
	}
	if c := CompareInt64(m.FileSize, other.FileSize); c != 0 {
		return c
	}
	if c := bytes.Compare(m.Checksum, other.Checksum); c != 0 {
		return c
	}
	if c := CompareNullString(m.GeneratedBy, other.GeneratedBy); c != 0 {
		return c
	}
	if c := CompareNullULID(m.CreatedBy, other.CreatedBy); c != 0 {
		return c
	}
	if c := CompareNullULID(m.ConvertedFrom, other.ConvertedFrom); c != 0 {
		return c
	}
	if c := m.Created.Compare(other.Created); c != 0 {
		return c
	}
	return m.Modified.Compare(other.Modified)
}

// Equal reports whether two Media values are field-for-field identical.
func (m *Media) Equal(other *Media) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (m *Media) Resource() resource.Resource {
	return resource.Media
}
