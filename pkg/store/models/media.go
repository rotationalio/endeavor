package models

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"net/http"

	"go.rtnl.ai/ulid"
)

// A file that can be uploaded by the user, mostly for use in LLM contexts.
type Media struct {
	BaseModel
	Name          string         // File name; defaults to the original 'filename.ext'
	Description   sql.NullString // Optional description for the file
	BlobstoreID   ulid.ULID      // ID for the file data in the blobstore
	ContentType   string         // MIME type; defaults to 'application/octet-stream'
	FileSize      int64          // Size of the file in bytes
	Checksum      string         // Cryptographic checksum of the file data
	CreatedBy     ulid.NullULID  // ID of the user who created this media (NULL when user is deleted)
	ConvertedFrom ulid.NullULID  // Optional ID of the Media that this Media was converted from

	data []byte // File data; is not stored in the database
}

func (m *Media) SetData(data []byte) {
	m.data = data
}

func (m *Media) Data() []byte {
	return m.data
}

// Returns true if the checksum of the file data is valid.
func (m *Media) ValidChecksum() bool {
	if m.FileSize != int64(len(m.data)) {
		return false
	}

	if m.data == nil {
		return false
	}

	sum := sha1.Sum(m.data)
	return hex.EncodeToString(sum[:]) == m.Checksum
}

// MediaListFilters optionally filters results for ListMedia (nil filter = no filter).
type MediaListFilters struct {
	ContentType *string    // when set, filter by content_type
	CreatedBy   *ulid.ULID // when set, filter by created_by
}

type MediaPage struct {
	Page
	Media []*Media
}

var _ Model = (*Media)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (m *Media) Prepare() (created bool, err error) {
	if created, err = m.BaseModel.Prepare(); err != nil {
		return created, err
	}

	// Only set these when we're creating a new [Media]
	if created {
		m.FileSize = int64(len(m.data))
		m.ContentType = http.DetectContentType(m.data)
		sum := sha1.Sum(m.data)
		m.Checksum = hex.EncodeToString(sum[:])
	}

	return created, err
}

func (m *Media) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.Name,
		&m.Description,
		&m.BlobstoreID,
		&m.ContentType,
		&m.FileSize,
		&m.Checksum,
		&m.CreatedBy,
		&m.ConvertedFrom,
		&m.Created,
		&m.Modified,
	)
}

func (m *Media) Params() []any {
	return []any{
		m.ID,
		m.Name,
		m.Description,
		m.BlobstoreID,
		m.ContentType,
		m.FileSize,
		m.Checksum,
		m.CreatedBy,
		m.ConvertedFrom,
		m.Created,
		m.Modified,
	}
}

func (m *Media) UpdateParams() []any {
	return []any{
		m.Name,
		m.Description,
		m.ContentType,
		m.Modified,
		m.ID,
	}
}
