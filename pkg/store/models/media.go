package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// A file that can be uploaded by the user, mostly for use in LLM contexts.
// TODO: convert ContentType to media.Type and use media.Type library for validation and extraction.
type Media struct {
	tidal.BaseModel
	Name          string         // File name; defaults to the original 'filename.ext'
	Description   sql.NullString // Optional description for the file
	URI           string         // Location where this file is stored
	ContentType   string         // MIME type; defaults to 'application/octet-stream'
	FileSize      int64          // Size of the file in bytes
	Checksum      []byte         // Cryptographic checksum of the file data
	CreatedBy     ulid.NullULID  // ID of the user who created this media (NULL when user is deleted)
	ConvertedFrom ulid.NullULID  // Optional ID of the Media that this Media was converted from

	data []byte // File data; is not stored in the database
}

var (
	_ tidal.Model    = (*Media)(nil)
	_ tidal.Preparer = (*Media)(nil)
)

//===========================================================================
// Database Methods
//===========================================================================

var mediaFields = [11]string{
	"id",
	"name",
	"description",
	"uri",
	"content_type",
	"file_size",
	"checksum",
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
		&m.ContentType,
		&m.FileSize,
		&m.Checksum,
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
			{Name: "content_type", Value: m.ContentType},
			{Name: "modified", Value: m.Modified},
			{Name: "id", Value: m.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "name", Value: m.Name},
			{Name: "description", Value: m.Description},
			{Name: "uri", Value: m.URI},
			{Name: "content_type", Value: m.ContentType},
			{Name: "file_size", Value: m.FileSize},
			{Name: "checksum", Value: m.Checksum},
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
		m.FileSize = int64(len(m.data))
		m.ContentType = http.DetectContentType(m.data)
		checksum := sha256.Sum256(m.data)
		m.Checksum = checksum[:]
		if strings.TrimSpace(m.Name) == "" {
			m.Name = strings.ToLower(m.ID.String()) + ".bin"
		}
	}
}

//===========================================================================
// Data Methods
//===========================================================================

func (m *Media) SetData(data []byte) {
	m.data = data
}

func (m *Media) Data() []byte {
	return m.data
}

// Returns true if the checksum of the file data is valid.
func (m *Media) ValidChecksum() bool {
	if m.data == nil {
		return false
	}

	if m.FileSize != int64(len(m.data)) {
		return false
	}

	sum := sha256.Sum256(m.data)

	return bytes.Equal(sum[:], m.Checksum)
}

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
	if c := strings.Compare(m.ContentType, other.ContentType); c != 0 {
		return c
	}
	if c := CompareInt64(m.FileSize, other.FileSize); c != 0 {
		return c
	}
	if c := bytes.Compare(m.Checksum, other.Checksum); c != 0 {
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
// The unexported data field is in-memory only and is excluded from comparison.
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
