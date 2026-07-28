package suite

import (
	"crypto/sha256"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// NewMedia returns a media row for conformance tests.
func NewMedia() *models.Media {
	suffix := ulid.MakeSecure().String()
	content := []byte("conformance media content")
	sum := sha256.Sum256(content)
	return &models.Media{
		Name:        fmt.Sprintf("Test Media %s", suffix),
		Description: sql.NullString{String: "Conformance media description", Valid: true},
		URI:         fmt.Sprintf("https://example.com/media/%s.bin", suffix),
		ContentType: media.DetectType(content),
		FileSize:    int64(len(content)),
		Checksum:    sum[:],
	}
}

// UpdateMedia mutates a media row for update roundtrip tests.
func UpdateMedia(m *models.Media) {
	m.Name = "Test Media 2"
	m.Description = sql.NullString{String: "Updated media description", Valid: true}
	m.ContentType = "application/json"
}
