package store_test

import (
	"strings"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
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

	rows, err := s.Store.ListMedia(ctx, (&filter.Filter{}).Where("id", filter.Eq, media.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMedia(media, rows[0]))

	retrieved, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMedia(media, retrieved))

	suite.UpdateMedia(retrieved)
	require.NoError(s.T(), s.Store.UpdateMedia(ctx, retrieved))

	updated, err := s.Store.RetrieveMedia(ctx, media.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMedia(retrieved, updated))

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

// TestMediaDuplicateChecksum verifies unique checksum identity is enforced.
func (s *storeSuite) TestMediaDuplicateChecksum() {
	ctx := s.Context()

	first := suite.NewMedia()
	first.Name = "shared-checksum-name.bin"
	require.NoError(s.T(), s.Store.CreateMedia(ctx, first))

	dup := suite.NewMedia()
	dup.Name = "shared-checksum-name.bin"
	require.ErrorIs(s.T(), s.Store.CreateMedia(ctx, dup), terrors.ErrAlreadyExists)
}

// TestMediaListByContentType verifies list filters by content_type.
func (s *storeSuite) TestMediaListByContentType() {
	ctx := s.Context()

	media := suite.NewMedia()
	media.SetData([]byte("%PDF-1.4"))
	require.NoError(s.T(), s.Store.CreateMedia(ctx, media))

	rows, err := s.Store.ListMedia(ctx, (&filter.Filter{}).
		Where("content_type", filter.Eq, "application/pdf").
		Where("id", filter.Eq, media.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMedia(media, rows[0]))
}

// TestMediaListByCreatedBy verifies list filters by created_by with AND semantics.
func (s *storeSuite) TestMediaListByCreatedBy() {
	ctx := s.Context()

	media := suite.NewMedia()
	media.SetData([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})
	media.CreatedBy = ulid.NullULID{ULID: suite.UserAID, Valid: true}
	require.NoError(s.T(), s.Store.CreateMedia(ctx, media))

	rows, err := s.Store.ListMedia(ctx, (&filter.Filter{}).
		Where("content_type", filter.Eq, "image/png").
		Where("created_by", filter.Eq, suite.UserAID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMedia(media, rows[0]))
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
// TODO: implement when GenerationMedia store can attach media_id before delete attempt.
func (s *storeSuite) TestMediaDeleteRestricted() {
	s.T().Skip("TODO: needs GenerationMedia store to attach media_id before delete attempt")
}

// TestMediaCreateRejectsExistingID verifies create rejects caller-supplied IDs.
// TODO: implement ErrNoIDOnCreate guard in CreateMedia once v1 parity is required.
func (s *storeSuite) TestMediaCreateRejectsExistingID() {
	s.T().Skip("TODO: implement ErrNoIDOnCreate guard in CreateMedia")
}
