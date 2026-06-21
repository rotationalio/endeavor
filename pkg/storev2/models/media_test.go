package models_test

import (
	"bytes"
	"database/sql"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestMediaCRUDConformance verifies Media satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMediaCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Media]{
		Table:  "media",
		Create: createConformanceMedia,
		Update: updateConformanceMedia,
		Equal:  equalMedia,
	})
}

func TestMedia_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		t.Run("NoData", func(t *testing.T) {
			media := &Media{Name: "test-media.bin"}
			media.Prepare(tidal.Create)
			assertBaseModelPrepared(t, &media.BaseModel, tidal.Create)
			require.Equal(t, "test-media.bin", media.Name)
			require.Equal(t, "text/plain; charset=utf-8", media.ContentType)
			require.Equal(t, int64(0), media.FileSize)
			require.False(t, media.ValidChecksum())
		})
		t.Run("ContentType", func(t *testing.T) {
			testCases := []struct {
				name        string
				data        []byte
				contentType string
			}{
				{
					name:        "binary",
					data:        []byte{0x00},
					contentType: "application/octet-stream",
				},
				{
					name:        "png",
					data:        []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
					contentType: "image/png",
				},
				{
					name:        "jpeg",
					data:        []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46},
					contentType: "image/jpeg",
				},
				{
					name:        "gif",
					data:        []byte("GIF89a"),
					contentType: "image/gif",
				},
				{
					name:        "pdf",
					data:        []byte("%PDF-1.4\n"),
					contentType: "application/pdf",
				},
				{
					name:        "text",
					data:        []byte("hello world\n"),
					contentType: "text/plain; charset=utf-8",
				},
			}
			for _, tc := range testCases {
				t.Run(tc.name, func(t *testing.T) {
					media := &Media{Name: "test-media.bin"}
					media.SetData(tc.data)
					media.Prepare(tidal.Create)
					assertBaseModelPrepared(t, &media.BaseModel, tidal.Create)
					require.Equal(t, tc.contentType, media.ContentType)
					require.Equal(t, int64(len(tc.data)), media.FileSize)
				})
			}
		})
	})
}

// equalMedia compares persisted Media fields and ignores in-memory-only data.
func equalMedia(a, b *Media) bool {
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
		equalTime(a.Created, b.Created) &&
		equalTime(a.Modified, b.Modified)
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceMedia() *Media {
	suffix := ulid.MakeSecure().String()
	return &Media{
		Name:        fmt.Sprintf("Test Media %s", suffix),
		Description: sql.NullString{String: "Conformance media description", Valid: true},
		URI:         fmt.Sprintf("https://example.com/media/%s.bin", suffix),
		ContentType: "text/plain; charset=utf-8",
	}
}

func updateConformanceMedia(m *Media) {
	m.Name = "Test Media 2"
	m.Description = sql.NullString{String: "Updated media description", Valid: true}
	m.ContentType = "application/json"
}
