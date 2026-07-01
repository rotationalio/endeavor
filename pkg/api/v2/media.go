package api

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Media API types and conversions for storev2 media.

//=============================================================================
// Media Types
//=============================================================================

// JSONFormsFile matches the format for HTML JSON Forms standard.
// See "EXAMPLE 9" in: https://www.w3.org/TR/html-json-forms/
type JSONFormsFile struct {
	Type string `json:"type"` // MIME type of the file
	Name string `json:"name"` // file name
	Body string `json:"body"` // base64 encoded file data
}

// Media is the API representation of a storev2 media.
type Media struct {
	ID            ulid.ULID      `json:"id,omitzero"`
	Name          string         `json:"name"`
	Description   string         `json:"description,omitzero"`
	ContentType   string         `json:"content_type"`
	FileSize      *int64         `json:"file_size,omitempty"`
	Checksum      string         `json:"checksum"`
	CreatedBy     ulid.ULID      `json:"created_by,omitzero"`
	ConvertedFrom ulid.ULID      `json:"converted_from,omitzero"`
	Created       time.Time      `json:"created,omitzero"`
	Modified      time.Time      `json:"modified,omitzero"`
	File          *JSONFormsFile `json:"file,omitempty"`
}

// MediaList is the paginated list response for media.
type MediaList struct {
	Page  *paging.Page `json:"page"`
	Media []*Media     `json:"media"`
}

// MediaListQuery binds list query parameters for media.
type MediaListQuery struct {
	paging.PageQuery
	ContentType string    `json:"content_type,omitempty"`
	CreatedBy   ulid.ULID `json:"created_by,omitempty"`
}

//=============================================================================
// Media Constructors
//=============================================================================

// NewMedia converts a storev2 media into an API media.
func NewMedia(m *models.Media) *Media {
	if m == nil {
		return nil
	}

	return &Media{
		ID:            m.ID,
		Name:          m.Name,
		Description:   stringValue(m.Description),
		ContentType:   m.ContentType,
		FileSize:      &m.FileSize,
		Checksum:      hex.EncodeToString(m.Checksum),
		CreatedBy:     ulidValue(m.CreatedBy),
		ConvertedFrom: ulidValue(m.ConvertedFrom),
		File: &JSONFormsFile{
			Type: m.ContentType,
			Name: m.Name,
			Body: base64.StdEncoding.EncodeToString(m.Data()),
		},
		Created:  m.Created.Time(),
		Modified: m.Modified.Time(),
	}
}

// NewMediaList builds a paginated media list response.
func NewMediaList(media []*models.Media, query *paging.PageQuery) *MediaList {
	out := &MediaList{
		Page:  paging.NewPage(query),
		Media: make([]*Media, 0, len(media)),
	}

	for _, m := range media {
		if m == nil {
			continue
		}
		out.Media = append(out.Media, NewMedia(m))
	}
	return out
}

//=============================================================================
// Media Conversions
//=============================================================================

// NormalizeFilename normalizes the filename by stripping directory components
// and returning a single base file name with no path components. If the filename
// is empty and [Media.ID] is set, the fallback filename ("<ULID>.bin") is applied.
// When [Media.ID] is zero (typical for create before persistence), an empty logical
// name stays empty so persistence can choose the fallback from the assigned row ID.
func (m *Media) NormalizeFilename() string {
	// Try to find a filename in the name or file field.
	if m.Name = strings.TrimSpace(m.Name); m.Name == "" && m.File != nil {
		m.Name = strings.TrimSpace(m.File.Name)
	}

	// Normalize path separators
	m.Name = filepath.ToSlash(strings.ReplaceAll(m.Name, `\`, `/`))

	// If there is a trailing slash, the filename is empty
	if len(m.Name) > 0 && m.Name[len(m.Name)-1] == '/' {
		m.Name = ""
	}

	// Get the base name, ignoring dot path components
	m.Name = filepath.Base(m.Name)
	if m.Name == "." || m.Name == ".." {
		m.Name = ""
	}

	// If the filename is still empty and we know the resource ID, use "<ULID>.bin".
	if m.Name == "" && !m.ID.IsZero() {
		m.Name = strings.ToLower(m.ID.String()) + ".bin"
	}

	return m.Name
}

// Normalize trims user-controlled string fields before validation or conversion.
func (m *Media) Normalize() {
	if m == nil {
		return
	}
	m.Name = m.NormalizeFilename()
	m.Description = strings.TrimSpace(m.Description)
}

// Model converts the API media into a store media.
func (m *Media) Model() (out *models.Media, err error) {
	if m == nil {
		return nil, nil
	}
	m.Normalize()

	out = &models.Media{
		BaseModel:     tidal.BaseModel{ID: m.ID, Created: fields.Time(m.Created), Modified: fields.Time(m.Modified)},
		Name:          m.Name,
		Description:   sql.NullString{String: m.Description, Valid: m.Description != ""},
		ContentType:   m.ContentType,
		CreatedBy:     nullULID(m.CreatedBy),
		ConvertedFrom: nullULID(m.ConvertedFrom),
	}

	if m.File != nil {
		var data []byte
		if data, err = base64.StdEncoding.DecodeString(m.File.Body); err != nil {
			return nil, err
		}

		out.SetData(data)
		sum := sha256.Sum256(data)
		out.Checksum = sum[:]
		out.FileSize = int64(len(data))

		if out.Name == "" {
			out.Name = m.File.Name
		}

		if out.ContentType == "" {
			out.ContentType = m.File.Type
		}

		if out.ContentType == "" || out.ContentType == "application/octet-stream" {
			out.ContentType = http.DetectContentType(data)
		}
	}

	return out, nil
}

//=============================================================================
// Media Validation
//=============================================================================

// Validate checks media payload constraints for create or update requests.
func (m *Media) Validate(create bool) (err error) {
	m.Normalize()

	if create && !m.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if create && m.File == nil {
		err = errors.ValidationError(err, errors.MissingField("file"))
	}
	if !create && m.File != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("file"))
	}
	if !m.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !m.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if m.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	// Fields that should not be set by the user
	if m.Checksum != "" {
		err = errors.ValidationError(err, errors.ReadOnlyField("checksum"))
	}
	if m.FileSize != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("file_size"))
	}
	if !m.CreatedBy.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created_by"))
	}
	if !m.ConvertedFrom.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("converted_from"))
	}

	return err
}

//=============================================================================
// Media IsZero
//=============================================================================

// IsZero returns true if the media is zero.
func (m *Media) IsZero() bool {
	return m == nil || (m.ID.IsZero() && m.Name == "" && m.Description == "" && m.ContentType == "" && m.FileSize == nil && m.Checksum == "" && m.CreatedBy.IsZero() && m.ConvertedFrom.IsZero() && m.Created.IsZero() && m.Modified.IsZero())
}
