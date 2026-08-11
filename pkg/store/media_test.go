package store_test

import (
	"fmt"
	"strings"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/store/suite/testdata"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// Media
//=============================================================================

// TestMediaCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestMediaCRUDRoundTrip() {
	ctx := s.Context()

	media := suite.NewMedia()
	require.NoError(s.T(), s.Store.CreateMedia(ctx, media))
	require.False(s.T(), media.ID.IsZero())

	rows, err := s.Store.ListMedia(ctx, filter.Where("id", filter.Eq, media.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), media.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), media.Equal(retrieved))

	suite.UpdateMedia(retrieved)
	require.NoError(s.T(), s.Store.UpdateMedia(ctx, retrieved))

	updated, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteMedia(ctx, media.ID))

	_, err = s.Store.RetrieveMedia(ctx, media.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestMediaCreateEmptyNameDefaults verifies create assigns a name when none is provided.
func (s *storeSuite) TestMediaCreateEmptyNameDefaults() {
	ctx := s.Context()

	media := suite.NewMedia()
	media.Name = ""
	require.NoError(s.T(), s.Store.CreateMedia(ctx, media))
	require.Equal(s.T(), strings.ToLower(media.ID.String())+".bin", media.Name)

	retrieved, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), media.Name, retrieved.Name)
}

// TestMediaDuplicateChecksum verifies multiple media rows may share a checksum.
func (s *storeSuite) TestMediaDuplicateChecksum() {
	ctx := s.Context()

	first := suite.NewMedia()
	first.Name = "shared-checksum-name.bin"
	require.NoError(s.T(), s.Store.CreateMedia(ctx, first))

	dup := suite.NewMedia()
	dup.Name = "shared-checksum-name-2.bin"
	dup.URI = first.URI
	dup.Checksum = append([]byte(nil), first.Checksum...)
	dup.FileSize = first.FileSize
	dup.ContentType = first.ContentType
	require.NoError(s.T(), s.Store.CreateMedia(ctx, dup))
	require.NotEqual(s.T(), first.ID, dup.ID)

	count, err := s.Store.CountMediaByChecksum(ctx, first.Checksum)
	require.NoError(s.T(), err)
	require.Equal(s.T(), int64(2), count)
}

// TestMediaListFilters verifies list filters by content_type and created_by.
func (s *storeSuite) TestMediaListFilters() {
	ctx := s.Context()
	t := s.T()

	s.applyTestFixture("list_media_filters.sql")

	s.Run("by content type", func() {
		rows, err := s.Store.ListMedia(ctx, filter.Where("content_type", filter.Eq, "application/pdf"))
		require.NoError(t, err)
		require.NotEmpty(t, rows)

		var found bool
		for _, row := range rows {
			require.Equal(t, "application/pdf", row.ContentType.String())
			if row.ID == testdata.ListFilterPDFMediaID {
				found = true
				require.Equal(t, "list-filter.pdf", row.Name)
			}
			require.NotEqual(t, testdata.ListFilterPNGMediaID, row.ID)
		}
		require.True(t, found, "list-filter pdf media not in filtered list")
	})

	s.Run("by created by", func() {
		rows, err := s.Store.ListMedia(ctx, filter.Where("content_type", filter.Eq, "image/png").
			And("created_by", filter.Eq, suite.UserAID))
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, testdata.ListFilterUserPNGMediaID, rows[0].ID)
		require.Equal(t, "list-filter-user.png", rows[0].Name)
	})
}

// TestMediaUpdatePreservesBlobMetadata verifies update does not mutate immutable blob fields.
func (s *storeSuite) TestMediaUpdatePreservesBlobMetadata() {
	ctx := s.Context()

	media := suite.NewMedia()
	require.NoError(s.T(), s.Store.CreateMedia(ctx, media))

	retrieved, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)

	originalURI := retrieved.URI
	originalSize := retrieved.FileSize
	originalChecksum := append([]byte(nil), retrieved.Checksum...)

	suite.UpdateMedia(retrieved)
	require.NoError(s.T(), s.Store.UpdateMedia(ctx, retrieved))

	updated, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), originalURI, updated.URI)
	require.Equal(s.T(), originalSize, updated.FileSize)
	require.Equal(s.T(), originalChecksum, updated.Checksum)
}

// TestMediaDeleteRestricted verifies media referenced by generation_media cannot be deleted.
func (s *storeSuite) TestMediaDeleteRestricted() {
	ctx := s.Context()

	require.NoError(s.T(), s.Store.CreateGenerationMedia(ctx, suite.NewGenerationMedia()))
	require.ErrorIs(s.T(), s.Store.DeleteMedia(ctx, suite.MediaID), terrors.ErrDeleteRestricted)
}

// TestMediaSearch verifies search returns media matching the query.
func (s *storeSuite) TestMediaSearch() {
	ctx := s.Context()

	s.applyTestFixture("list_media_filters.sql")

	// Search that returns no results
	rows, err := s.Store.SearchMedia(ctx, "nonexistent", filter.New())
	require.NoError(s.T(), err)
	for _, row := range rows {
		fmt.Println(row.Name)
	}
	require.Empty(s.T(), rows)

	// Search that returns one result
	rows, err = s.Store.SearchMedia(ctx, "architecture", filter.New())
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), testdata.ListFilterPDFMediaID, rows[0].ID)
	require.Equal(s.T(), "list-filter.pdf", rows[0].Name)

	// Search is case insensitive
	rows, err = s.Store.SearchMedia(ctx, "ArCHiTEcTuRe", filter.New())
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), testdata.ListFilterPDFMediaID, rows[0].ID)
	require.Equal(s.T(), "list-filter.pdf", rows[0].Name)

	// Search that returns multiple results
	rows, err = s.Store.SearchMedia(ctx, "image", filter.New())
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 2)
	require.Equal(s.T(), testdata.ListFilterPNGMediaID, rows[0].ID)
	require.Equal(s.T(), "list-filter.png", rows[0].Name)
	require.Equal(s.T(), testdata.ListFilterUserPNGMediaID, rows[1].ID)
	require.Equal(s.T(), "list-filter-user.png", rows[1].Name)

	// Empty search returns all media
	rows, err = s.Store.SearchMedia(ctx, "", filter.New())
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 4)

	// Only return PNG media
	rows, err = s.Store.SearchMedia(ctx, "", filter.Where("content_type", filter.Eq, "image/png"))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 2)
	require.Equal(s.T(), testdata.ListFilterPNGMediaID, rows[0].ID)
	require.Equal(s.T(), "list-filter.png", rows[0].Name)
	require.Equal(s.T(), testdata.ListFilterUserPNGMediaID, rows[1].ID)
	require.Equal(s.T(), "list-filter-user.png", rows[1].Name)

	// Return PNG media with the search query
	rows, err = s.Store.SearchMedia(ctx, "user", filter.Where("content_type", filter.Eq, "image/png"))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), testdata.ListFilterUserPNGMediaID, rows[0].ID)
	require.Equal(s.T(), "list-filter-user.png", rows[0].Name)
}
