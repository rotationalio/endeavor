package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Transaction methods
//===========================================================================

func (t *Tx) ListReviews(page *models.ReviewCursor) (*models.ReviewPage, error) {
	mustOn("OnListReviews", t.OnListReviews)
	return t.OnListReviews(page)
}

func (t *Tx) CreateReview(in *models.Review) error {
	mustOn("OnCreateReview", t.OnCreateReview)
	return t.OnCreateReview(in)
}

func (t *Tx) RetrieveReview(id ulid.ULID) (*models.Review, error) {
	mustOn("OnRetrieveReview", t.OnRetrieveReview)
	return t.OnRetrieveReview(id)
}

func (t *Tx) LookupReview(experimentID, userID ulid.ULID) (*models.Review, error) {
	mustOn("OnLookupReview", t.OnLookupReview)
	return t.OnLookupReview(experimentID, userID)
}

func (t *Tx) UpdateReview(in *models.Review) error {
	mustOn("OnUpdateReview", t.OnUpdateReview)
	return t.OnUpdateReview(in)
}

func (t *Tx) UpdateReviewCounts(reviewID ulid.ULID) (err error) {
	mustOn("OnUpdateReviewCounts", t.OnUpdateReviewCounts)
	return t.OnUpdateReviewCounts(reviewID)
}

func (t *Tx) DeleteReview(id ulid.ULID) error {
	mustOn("OnDeleteReview", t.OnDeleteReview)
	return t.OnDeleteReview(id)
}

//===========================================================================
// Review Store methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error) {
	mustOn("OnListReviews", s.OnListReviews)
	return s.OnListReviews(ctx, page)
}

func (s *Store) CreateReview(ctx context.Context, in *models.Review) error {
	mustOn("OnCreateReview", s.OnCreateReview)
	return s.OnCreateReview(ctx, in)
}

func (s *Store) RetrieveReview(ctx context.Context, id ulid.ULID) (*models.Review, error) {
	mustOn("OnRetrieveReview", s.OnRetrieveReview)
	return s.OnRetrieveReview(ctx, id)
}

func (s *Store) LookupReview(ctx context.Context, experimentID, userID ulid.ULID) (*models.Review, error) {
	mustOn("OnLookupReview", s.OnLookupReview)
	return s.OnLookupReview(ctx, experimentID, userID)
}

func (s *Store) UpdateReview(ctx context.Context, in *models.Review) error {
	mustOn("OnUpdateReview", s.OnUpdateReview)
	return s.OnUpdateReview(ctx, in)
}

func (s *Store) UpdateReviewCounts(ctx context.Context, reviewID ulid.ULID) error {
	mustOn("OnUpdateReviewCounts", s.OnUpdateReviewCounts)
	return s.OnUpdateReviewCounts(ctx, reviewID)
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteReview", s.OnDeleteReview)
	return s.OnDeleteReview(ctx, id)
}
