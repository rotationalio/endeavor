package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Comment
//=============================================================================

// TestCommentCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestCommentCRUDRoundTrip() {
	ctx := s.Context()

	comment := suite.NewComment()
	require.NoError(s.T(), s.Store.CreateComment(ctx, comment))
	require.False(s.T(), comment.ID.IsZero())

	rows, err := s.Store.ListComments(ctx, (&filter.Filter{}).Where("id", filter.Eq, comment.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), comment.Content, rows[0].Content)

	retrieved, err := s.Store.RetrieveComment(ctx, comment.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), comment.Content, retrieved.Content)

	suite.UpdateComment(retrieved)
	require.NoError(s.T(), s.Store.UpdateComment(ctx, retrieved))

	updated, err := s.Store.RetrieveComment(ctx, comment.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Content, updated.Content)

	require.NoError(s.T(), s.Store.DeleteComment(ctx, comment.ID))

	_, err = s.Store.RetrieveComment(ctx, comment.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestCommentMissingUser verifies create rejects a missing user reference.
func (s *storeSuite) TestCommentMissingUser() {
	comment := suite.NewComment()
	comment.UserID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateComment(s.Context(), comment), terrors.ErrMissingReference)
}

// TestCommentUpdatePreservesObject verifies update does not mutate object or user columns.
func (s *storeSuite) TestCommentUpdatePreservesObject() {
	ctx := s.Context()

	comment := suite.NewComment()
	require.NoError(s.T(), s.Store.CreateComment(ctx, comment))

	retrieved, err := s.Store.RetrieveComment(ctx, comment.ID)
	require.NoError(s.T(), err)

	retrieved.ObjectID = ulid.MakeSecure()
	retrieved.ObjectType = enum.ContentTypeGeneration
	retrieved.UserID = ulid.MakeSecure()
	suite.UpdateComment(retrieved)
	require.NoError(s.T(), s.Store.UpdateComment(ctx, retrieved))

	updated, err := s.Store.RetrieveComment(ctx, comment.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.ExperimentID, updated.ObjectID)
	require.Equal(s.T(), enum.ContentTypeExperiment, updated.ObjectType)
	require.Equal(s.T(), suite.UserAID, updated.UserID)
}

// TestCommentListByObject verifies list filters by object_id and object_type.
func (s *storeSuite) TestCommentListByObject() {
	ctx := s.Context()
	t := s.T()

	// Must match suite/testdata/*/list_comments_by_object.sql.
	targetCommentID, _ := ulid.UUID("00000000-0000-4000-8000-00000000004d")
	decoyCommentID, _ := ulid.UUID("00000000-0000-4000-8000-00000000004e")

	require.NoError(t, suite.ApplyFixture(ctx, s.DB, s.DSN().Provider, "list_comments_by_object.sql"))

	rows, err := s.Store.ListComments(ctx, (&filter.Filter{}).
		Where("object_id", filter.Eq, suite.ExperimentID).
		Where("object_type", filter.Eq, enum.ContentTypeExperiment))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, targetCommentID, rows[0].ID)
	require.NotEqual(t, decoyCommentID, rows[0].ID)
}
