package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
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

	rows, err := s.Store.ListReviews(ctx, filter.Where("id", filter.Eq, review.ID))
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

// TestCalculateReviewProgress verifies completion counts only scores attached
// to the review's reviewer assignment.
func (s *storeSuite) TestCalculateReviewProgress() {
	ctx := s.Context()
	t := s.T()

	// Create a review and complete it

	review := suite.NewReview()
	require.NoError(t, s.Store.CreateReview(ctx, review))
	getID := review.ID

	score := suite.NewScore()
	score.ReviewID = ulid.NullULID{ULID: review.ID, Valid: true}
	require.NoError(t, s.Store.CreateScore(ctx, score))

	// Create an unrelated review and complete it

	review = suite.NewReview()
	review.UserID = suite.UserBID
	require.NoError(t, s.Store.CreateReview(ctx, review))

	score = suite.NewScore()
	score.ReviewerID = suite.UserBID
	score.ReviewID = ulid.NullULID{ULID: review.ID, Valid: true}
	require.NoError(t, s.Store.CreateScore(ctx, score))

	// We should only see the 1 completed of 1 review for that one review ID

	progress, err := s.Store.CalculateReviewProgress(ctx, getID)
	require.NoError(t, err)
	require.Equal(t, int64(1), progress.Completed)
	require.Equal(t, int64(1), progress.Total)
}

// TestUpdateReviewProgress verifies invited reviews remain incomplete until
// their expected human score set is complete, then become completed.
func (s *storeSuite) TestUpdateReviewProgress() {
	ctx := s.Context()
	t := s.T()

	review := suite.NewReview()
	require.NoError(t, s.Store.CreateReview(ctx, review))

	progress, err := s.Store.UpdateReviewProgress(ctx, review.ID)
	require.NoError(t, err)
	require.Equal(t, int64(0), progress.Completed)
	require.Equal(t, int64(1), progress.Total)

	current, err := s.Store.RetrieveReview(ctx, review.ID)
	require.NoError(t, err)
	require.Equal(t, enum.ReviewStatusInvited, current.Status)

	score := suite.NewScore()
	score.ReviewID = ulid.NullULID{ULID: review.ID, Valid: true}
	require.NoError(t, s.Store.CreateScore(ctx, score))

	progress, err = s.Store.UpdateReviewProgress(ctx, review.ID)
	require.NoError(t, err)
	require.Equal(t, int64(1), progress.Completed)
	require.Equal(t, int64(1), progress.Total)

	current, err = s.Store.RetrieveReview(ctx, review.ID)
	require.NoError(t, err)
	require.Equal(t, enum.ReviewStatusCompleted, current.Status)
}

// TestUpdateReviewProgressZeroExpected verifies reviews with no generation or
// human metric work complete without a division-by-zero path.
func (s *storeSuite) TestUpdateReviewProgressZeroExpected() {
	ctx := s.Context()
	t := s.T()

	experiment := suite.NewExperiment()
	experiment.Name = "Empty Review Progress Experiment"
	experiment.Slug = "empty-review-progress-experiment"
	require.NoError(t, s.Store.CreateExperiment(ctx, experiment))

	review := &models.Review{
		ExperimentID: experiment.ID,
		UserID:       suite.UserAID,
		Status:       enum.ReviewStatusInvited,
	}
	require.NoError(t, s.Store.CreateReview(ctx, review))

	progress, err := s.Store.UpdateReviewProgress(ctx, review.ID)
	require.NoError(t, err)
	require.Equal(t, int64(0), progress.Completed)
	require.Equal(t, int64(0), progress.Total)

	current, err := s.Store.RetrieveReview(ctx, review.ID)
	require.NoError(t, err)
	require.Equal(t, enum.ReviewStatusCompleted, current.Status)
}
