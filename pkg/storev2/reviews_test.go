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
// Review
//=============================================================================

// TestReviewCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestReviewCRUDRoundTrip() {
	ctx := s.Context()

	review := suite.NewReview()
	require.NoError(s.T(), s.Store.CreateReview(ctx, review))
	require.False(s.T(), review.ID.IsZero())

	rows, err := s.Store.ListReviews(ctx, (&filter.Filter{}).Where("id", filter.Eq, review.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), enum.ReviewStatusInvited, rows[0].Status)

	retrieved, err := s.Store.RetrieveReview(ctx, review.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.ExperimentID, retrieved.ExperimentID)

	suite.UpdateReview(retrieved)
	require.NoError(s.T(), s.Store.UpdateReview(ctx, retrieved))

	updated, err := s.Store.RetrieveReview(ctx, review.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), enum.ReviewStatusInProgress, updated.Status)

	require.NoError(s.T(), s.Store.DeleteReview(ctx, review.ID))

	_, err = s.Store.RetrieveReview(ctx, review.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestReviewMissingReference verifies create rejects missing foreign keys.
func (s *storeSuite) TestReviewMissingReference() {
	ctx := s.Context()
	t := s.T()

	s.Run("missing experiment", func() {
		review := suite.NewReview()
		review.ExperimentID = ulid.MakeSecure()
		require.ErrorIs(t, s.Store.CreateReview(ctx, review), terrors.ErrMissingReference)
	})

	s.Run("missing user", func() {
		review := suite.NewReview()
		review.UserID = ulid.MakeSecure()
		require.ErrorIs(t, s.Store.CreateReview(ctx, review), terrors.ErrMissingReference)
	})
}
