package api

import (
	"crypto/sha1"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Media
//===========================================================================

// UploadedFile matches the format for HTML JSON Forms standard.
// See "EXAMPLE 9" in: https://www.w3.org/TR/html-json-forms/
type UploadedFile struct {
	Type string `json:"type"` // MIME type of the file
	Name string `json:"name"` // file name
	Body string `json:"body"` // base64 encoded file data
}

type Media struct {
	ID            ulid.ULID     `json:"id,omitempty"`
	Name          string        `json:"name,omitempty"`
	Description   string        `json:"description,omitempty"`
	ContentType   string        `json:"content_type,omitempty"`
	FileSize      int64         `json:"file_size,omitempty"`
	Checksum      string        `json:"checksum,omitempty"`
	CreatedBy     ulid.ULID     `json:"created_by,omitempty"`
	ConvertedFrom ulid.ULID     `json:"converted_from,omitempty"`
	Created       time.Time     `json:"created,omitempty"`
	Modified      time.Time     `json:"modified,omitempty"`
	File          *UploadedFile `json:"file,omitempty"`
}

func NewMedia(m *models.Media) *Media {
	out := &Media{
		ID:          m.ID,
		Name:        m.Name,
		ContentType: m.ContentType,
		FileSize:    m.FileSize,
		Checksum:    m.Checksum,
		Created:     m.Created,
		Modified:    m.Modified,
		File: &UploadedFile{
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

func (m *Media) Model() (out *models.Media, err error) {
	out = &models.Media{
		Name:          m.Name,
		Description:   sql.NullString{String: m.Description, Valid: m.Description != ""},
		ContentType:   m.ContentType,
		CreatedBy:     ulid.NullULID{ULID: m.CreatedBy, Valid: !m.CreatedBy.IsZero()},
		ConvertedFrom: ulid.NullULID{ULID: m.ConvertedFrom, Valid: !m.ConvertedFrom.IsZero()},
	}

	if m.File != nil {
		if out.Name == "" {
			out.Name = m.File.Name
		}

		if out.ContentType == "" {
			out.ContentType = m.File.Type
		}

		var data []byte
		if data, err = base64.StdEncoding.DecodeString(m.File.Body); err != nil {
			return nil, err
		}

		out.SetData(data)
		sum := sha1.Sum(data)
		out.Checksum = hex.EncodeToString(sum[:])
		out.FileSize = int64(len(data))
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

func (q *MediaListQuery) MediaListFilters() *models.MediaListFilters {
	return &models.MediaListFilters{
		ContentType: q.ContentType,
		CreatedBy:   q.CreatedBy,
	}
}
