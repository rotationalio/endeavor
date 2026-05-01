package models

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"net/http"
	"strings"

	"go.rtnl.ai/ulid"
)

// A file that can be uploaded by the user, mostly for use in LLM contexts.
type Media struct {
	BaseModel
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

// MediaCursor filters results for ListMedia and acts as the cursor for the page.
type MediaCursor struct {
	ULIDCursor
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
		// TODO: prepare these when a user uploads a file, not in this function (for later)
		m.FileSize = int64(len(m.data))
		m.ContentType = http.DetectContentType(m.data)
		checksum := sha256.Sum256([]byte(m.Name)) //TODO: placeholder for now, should be the actual file data
		m.Checksum = checksum[:]
		if strings.TrimSpace(m.Name) == "" {
			m.Name = strings.ToLower(m.ID.String()) + ".bin"
		}
	}

	return created, err
}

func (m *Media) Scan(scanner Scanner) error {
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

func (m *Media) Params() []any {
	return []any{
		m.ID,
		m.Name,
		m.Description,
		m.URI,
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
	// NOTE: if you need to update the URI, file size, or checksum, then a new
	// [Media] should be created.
	return []any{
		m.Name,
		m.Description,
		m.ContentType,
		m.Modified,
		m.ID,
	}
}
