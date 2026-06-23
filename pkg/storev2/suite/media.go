package suite

import (
	"bytes"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewMedia returns a media row for conformance tests.
func NewMedia() *models.Media {
	suffix := ulid.MakeSecure().String()
	media := &models.Media{
		Name:        fmt.Sprintf("Test Media %s", suffix),
		Description: sql.NullString{String: "Conformance media description", Valid: true},
		URI:         fmt.Sprintf("https://example.com/media/%s.bin", suffix),
	}
	media.SetData([]byte("conformance media content"))
	return media
}

// UpdateMedia mutates a media row for update roundtrip tests.
func UpdateMedia(m *models.Media) {
	m.Name = "Test Media 2"
	m.Description = sql.NullString{String: "Updated media description", Valid: true}
	m.ContentType = "application/json"
}

// EqualMedia compares persisted media fields and ignores in-memory-only data.
func EqualMedia(a, b *models.Media) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Description == b.Description &&
		a.URI == b.URI &&
		a.ContentType == b.ContentType &&
		a.FileSize == b.FileSize &&
		bytes.Equal(a.Checksum, b.Checksum) &&
		a.CreatedBy == b.CreatedBy &&
		a.ConvertedFrom == b.ConvertedFrom &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
