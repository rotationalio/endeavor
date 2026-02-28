package api

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Media
//===========================================================================

// JSONFormsFile matches the format for HTML JSON Forms standard.
// See "EXAMPLE 9" in: https://www.w3.org/TR/html-json-forms/
type JSONFormsFile struct {
	Type string `json:"type"` // MIME type of the file
	Name string `json:"name"` // file name
	Body string `json:"body"` // base64 encoded file data
}

type Media struct {
	ID            ulid.ULID      `json:"id,omitempty"`
	Name          string         `json:"name,omitempty"`
	Description   string         `json:"description,omitempty"`
	ContentType   string         `json:"content_type,omitempty"`
	FileSize      *int64         `json:"file_size,omitempty"`
	Checksum      string         `json:"checksum,omitempty"`
	CreatedBy     ulid.ULID      `json:"created_by,omitempty"`
	ConvertedFrom ulid.ULID      `json:"converted_from,omitempty"`
	Created       time.Time      `json:"created,omitempty"`
	Modified      time.Time      `json:"modified,omitempty"`
	File          *JSONFormsFile `json:"file,omitempty"`
}

func (m *Media) Validate(isCreate bool, isUpdate bool) (err error) {
	if isCreate {
		if m.File == nil {
			err = ValidationError(err, MissingField("file"))
		}

		if !m.ID.IsZero() {
			err = ValidationError(err, ReadOnlyField("id"))
		}
	}

	if isUpdate {
		if m.File != nil {
			err = ValidationError(err, ReadOnlyField("file"))
		}

		if m.ID.IsZero() {
			err = ValidationError(err, MissingField("id"))
		}
	}

	// Fields that should not be set by the user anytime
	if m.Checksum != "" {
		err = ValidationError(err, ReadOnlyField("checksum"))
	}

	if m.FileSize != nil {
		err = ValidationError(err, ReadOnlyField("file_size"))
	}

	if !m.CreatedBy.IsZero() {
		err = ValidationError(err, ReadOnlyField("created_by"))
	}

	if !m.ConvertedFrom.IsZero() {
		err = ValidationError(err, ReadOnlyField("converted_from"))
	}

	return err
}

func NewMedia(m *models.Media) *Media {
	fileSize := m.FileSize

	out := &Media{
		ID:          m.ID,
		Name:        m.Name,
		ContentType: m.ContentType,
		FileSize:    &fileSize,
		Checksum:    hex.EncodeToString(m.Checksum),
		Created:     m.Created,
		Modified:    m.Modified,
		File: &JSONFormsFile{
			Type: m.ContentType,
			Name: m.Name,
			Body: base64.StdEncoding.EncodeToString(m.Data()),
		},
	}

	if m.Description.Valid {
		out.Description = m.Description.String
	}

	if m.CreatedBy.Valid {
		out.CreatedBy = m.CreatedBy.ULID
	}

	if m.ConvertedFrom.Valid {
		out.ConvertedFrom = m.ConvertedFrom.ULID
	}

	return out
}

// Convert the API media to a store media model, including setting the file
// data, checksum, and file size.
func (m *Media) Model() (out *models.Media, err error) {
	out = &models.Media{
		Name:          m.Name,
		Description:   sql.NullString{String: m.Description, Valid: m.Description != ""},
		ContentType:   m.ContentType,
		CreatedBy:     ulid.NullULID{ULID: m.CreatedBy, Valid: !m.CreatedBy.IsZero()},
		ConvertedFrom: ulid.NullULID{ULID: m.ConvertedFrom, Valid: !m.ConvertedFrom.IsZero()},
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

//===========================================================================
// Media List
//===========================================================================

type MediaList struct {
	Page  *paging.Page `json:"page"`
	Media []*Media     `json:"media"`
}

func NewMediaList(page *models.MediaPage) (out *MediaList, err error) {
	out = &MediaList{
		Media: make([]*Media, 0, len(page.Media)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Media)); err != nil {
		return nil, err
	}

	for _, m := range page.Media {
		out.Media = append(out.Media, NewMedia(m))
	}

	return out, nil
}

//===========================================================================
// Media List Query
//===========================================================================

type MediaListQuery struct {
	paging.PageQuery
	ContentType *string    `json:"content_type,omitempty"`
	CreatedBy   *ulid.ULID `json:"created_by,omitempty"`
}

func (q *MediaListQuery) MediaCursor() *models.MediaCursor {
	return &models.MediaCursor{
		ULIDCursor:  *models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)),
		ContentType: q.ContentType,
		CreatedBy:   q.CreatedBy,
	}
}
