package api

import (
	"database/sql"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

const (
	apiMediaPrefix    = "/v2/media"               // API prefix for media endpoints
	mediaDLPathTempl  = "/%s/download/%s"         // DownloadURL path template (should match below)
	MediaDownloadPath = "/:id/download/:filename" // Router path template (should match above)
)

//=============================================================================
// Media Types
//=============================================================================

// Media is the API representation of a storev2 media. May be uploaded via a
// multipart form with the file included.
type Media struct {
	DTO
	Name          string            `form:"name" json:"name"`
	Description   string            `form:"description" json:"description,omitzero"`
	ContentType   media.Type        `form:"content_type" json:"content_type"`
	Modality      modality.Modality `form:"modality" json:"modality,omitzero"`
	FileSize      *int64            `form:"file_size" json:"file_size,omitempty"`
	Checksum      string            `form:"checksum" json:"checksum"`
	CreatedBy     ulid.ULID         `form:"created_by" json:"created_by,omitzero"`
	ConvertedFrom ulid.ULID         `form:"converted_from" json:"converted_from,omitzero"`

	// When uploading a file with a multipart form, the file will be included.
	// This field is not populated when retrieving media metadata via JSON.
	File *multipart.FileHeader `form:"file"`

	// The download URL for the media file for authenticated users; for
	// unauthenticated access, use the "pkg/server/media" grant-based
	// download URL generation. Only populated when retrieving media metadata
	// via JSON, not accepted via the multipart form.
	//
	// Example: https://endeavor.example.com/v2/media/{id}/download/{filename}
	DownloadURL string `json:"download_url,omitempty"`
}

type MediaThumbnail struct {
	URL string `json:"url"`
	Alt string `json:"alt,omitzero"`
}

func (m *Media) URL() string {
	if m == nil || m.ID.IsZero() {
		return "#undef"
	}
	return apiMediaPrefix + "/" + m.ID.String()
}

// MediaList is the paginated list response for media.
type MediaList struct {
	Page  *paging.Page `json:"page"`
	Media []*Media     `json:"media"`
}

// MediaListQuery binds list query parameters for media.
type MediaListQuery struct {
	paging.PageQuery
	ContentType media.Type `form:"content_type" json:"content_type,omitempty"`
	CreatedBy   ulid.ULID  `form:"created_by" json:"created_by,omitempty"`
}

// MediaSearchQuery extends a MediaListQuery with a text search query.
type MediaSearchQuery struct {
	MediaListQuery
	Modality modality.Modality `form:"modality" json:"modality,omitempty"`
	Unknown  *bool             `form:"unknown" json:"unknown,omitempty"`
	Query    string            `form:"query" json:"query,omitempty"`
}

//=============================================================================
// Media Constructors
//=============================================================================

// NewMedia converts a storev2 media into an API media.
func NewMedia(m *models.Media, baseURL *url.URL) *Media {
	if m == nil {
		return nil
	}
	if baseURL == nil {
		return nil
	}

	return &Media{
		DTO:           DTO{ID: m.ID, Created: m.Created.Time(), Modified: m.Modified.Time()},
		Name:          m.Name,
		Description:   stringValue(m.Description),
		ContentType:   m.ContentType,
		Modality:      m.Modality,
		FileSize:      &m.FileSize,
		Checksum:      hex.EncodeToString(m.Checksum),
		CreatedBy:     ulidValue(m.CreatedBy),
		ConvertedFrom: ulidValue(m.ConvertedFrom),
		DownloadURL:   baseURL.ResolveReference(&url.URL{Path: fmt.Sprintf(apiMediaPrefix+mediaDLPathTempl, m.ID, url.PathEscape(m.Name))}).String(),
	}
}

// NewMediaList builds a paginated media list response.
func NewMediaList(media []*models.Media, query *paging.PageQuery, baseURL *url.URL) *MediaList {
	out := &MediaList{
		Page:  paging.NewPage(query),
		Media: make([]*Media, 0, len(media)),
	}

	for _, m := range media {
		if m == nil {
			continue
		}
		out.Media = append(out.Media, NewMedia(m, baseURL))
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
	// Try to find a filename in the name or uploaded file field.
	if m.Name = strings.TrimSpace(m.Name); m.Name == "" && m.File != nil {
		m.Name = strings.TrimSpace(m.File.Filename)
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
		Modality:      m.Modality,
		CreatedBy:     nullULID(m.CreatedBy),
		ConvertedFrom: nullULID(m.ConvertedFrom),
	}

	return out, nil
}

//=============================================================================
// Media Validation
//=============================================================================

// Validate checks media payload constraints for create or update requests. This method
// requires the media ID to be passed in to ensure that normalization utilizes the ID
// field in the filename fallback.
func (m *Media) Validate(method string, id ulid.ULID) (err error) {
	// First check the DTO constaints
	err = m.DTO.Validate(method)

	// Set the ID on the media to ensure normalization utilizes the ID field.
	m.ID = id
	m.Normalize()

	// Only allow a file on create
	if method == http.MethodPost {
		if m.File == nil {
			err = errors.ValidationError(err, errors.MissingField("file"))
		}
	} else {
		if m.File != nil {
			err = errors.ValidationError(err, errors.ReadOnlyField("file"))
		}
	}

	if m.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if m.Checksum != "" {
		err = errors.ValidationError(err, errors.ReadOnlyField("checksum"))
	}
	if m.FileSize != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("file_size"))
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
	return m == nil || (m.ID.IsZero() && m.Name == "" && m.Description == "" && m.ContentType == "" && m.Modality.IsZero() && m.FileSize == nil && m.Checksum == "" && m.CreatedBy.IsZero() && m.ConvertedFrom.IsZero() && m.Created.IsZero() && m.Modified.IsZero())
}
