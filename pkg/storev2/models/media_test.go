package models_test

import (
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
		Table: "media",
		Create: func() *Media {
			suffix := ulid.MakeSecure().String()
			return &Media{Name: fmt.Sprintf("Test Media %s", suffix), URI: fmt.Sprintf("https://example.com/media/%s.bin", suffix)}
		},
		Update: func(m *Media) {
			m.Name = "Test Media 2"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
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
