package models_test

import (
	"database/sql"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/ulid"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestMediaCRUDConformance verifies Media satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMediaCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Media]{
		Table:  "media",
		Create: suite.NewMedia,
		Update: suite.UpdateMedia,
	})
}

func TestMedia_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		t.Run("PreservesUploadMetadata", func(t *testing.T) {
			row := &Media{
				Name:        "test-media.bin",
				ContentType: media.ImagePNG,
				FileSize:    42,
				Checksum:    []byte{0x01, 0x02},
				AIGenerated: true,
				ModelName:   sql.NullString{String: "test-model", Valid: true},
			}
			row.Prepare(tidal.Create)
			suite.AssertBaseModelPrepared(t, &row.BaseModel, tidal.Create)
			require.Equal(t, "test-media.bin", row.Name)
			require.Equal(t, media.ImagePNG, row.ContentType)
			require.Equal(t, int64(42), row.FileSize)
			require.Equal(t, []byte{0x01, 0x02}, row.Checksum)
			require.True(t, row.AIGenerated)
			require.Equal(t, sql.NullString{String: "test-model", Valid: true}, row.ModelName)
		})

		t.Run("DefaultAIGenerated", func(t *testing.T) {
			row := &Media{Name: "test.bin"}
			row.Prepare(tidal.Create)
			require.False(t, row.AIGenerated)
		})

		t.Run("EmptyNameUsesIDFallback", func(t *testing.T) {
			row := &Media{}
			row.ID = ulid.Make()
			row.Prepare(tidal.Create)
			require.Equal(t, strings.ToLower(row.ID.String())+".bin", row.Name)
		})

		t.Run("DefaultContentType", func(t *testing.T) {
			row := &Media{Name: "test.bin"}
			row.Prepare(tidal.Create)
			require.Equal(t, media.ApplicationOctetStream, row.ContentType)
		})
	})
}
