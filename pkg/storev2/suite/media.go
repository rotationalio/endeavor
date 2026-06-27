package suite

import (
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
