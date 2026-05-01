package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Transaction methods
//===========================================================================

func (t *Tx) ListReviews(page *models.ReviewCursor) (*models.ReviewPage, error) {
	t.incCall("ListReviews")
	mustOn("OnListReviews", t.OnListReviews)
	return t.OnListReviews(page)
}

func (t *Tx) CreateReview(in *models.Review) error {
	t.incCall("CreateReview")
	mustOn("OnCreateReview", t.OnCreateReview)
	return t.OnCreateReview(in)
}

func (t *Tx) RetrieveReview(id ulid.ULID) (*models.Review, error) {
	t.incCall("RetrieveReview")
	mustOn("OnRetrieveReview", t.OnRetrieveReview)
	return t.OnRetrieveReview(id)
}

func (t *Tx) LookupReview(experimentID, userID ulid.ULID) (*models.Review, error) {
	t.incCall("LookupReview")
	mustOn("OnLookupReview", t.OnLookupReview)
	return t.OnLookupReview(experimentID, userID)
}

func (t *Tx) UpdateReview(in *models.Review) error {
	t.incCall("UpdateReview")
	mustOn("OnUpdateReview", t.OnUpdateReview)
	return t.OnUpdateReview(in)
}

func (t *Tx) UpdateReviewCounts(reviewID ulid.ULID) (err error) {
	t.incCall("UpdateReviewCounts")
	mustOn("OnUpdateReviewCounts", t.OnUpdateReviewCounts)
	return t.OnUpdateReviewCounts(reviewID)
}

func (t *Tx) DeleteReview(id ulid.ULID) error {
	t.incCall("DeleteReview")
	mustOn("OnDeleteReview", t.OnDeleteReview)
	return t.OnDeleteReview(id)
}

//===========================================================================
// Review Store methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error) {
	s.incCall("ListReviews")
	fn, _ := s.takeOn("OnListReviews").(func(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error))
	mustOn("OnListReviews", fn)
	return fn(ctx, page)
}

func (s *Store) CreateReview(ctx context.Context, in *models.Review) error {
	s.incCall("CreateReview")
	fn, _ := s.takeOn("OnCreateReview").(func(context.Context, *models.Review) error)
	mustOn("OnCreateReview", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveReview(ctx context.Context, id ulid.ULID) (*models.Review, error) {
	s.incCall("RetrieveReview")
	fn, _ := s.takeOn("OnRetrieveReview").(func(context.Context, ulid.ULID) (*models.Review, error))
	mustOn("OnRetrieveReview", fn)
	return fn(ctx, id)
}

func (s *Store) LookupReview(ctx context.Context, experimentID, userID ulid.ULID) (*models.Review, error) {
	s.incCall("LookupReview")
	fn, _ := s.takeOn("OnLookupReview").(func(ctx context.Context, experimentID, userID ulid.ULID) (*models.Review, error))
	mustOn("OnLookupReview", fn)
	return fn(ctx, experimentID, userID)
}

func (s *Store) UpdateReview(ctx context.Context, in *models.Review) error {
	s.incCall("UpdateReview")
	fn, _ := s.takeOn("OnUpdateReview").(func(context.Context, *models.Review) error)
	mustOn("OnUpdateReview", fn)
	return fn(ctx, in)
}

func (s *Store) UpdateReviewCounts(ctx context.Context, reviewID ulid.ULID) error {
	s.incCall("UpdateReviewCounts")
	fn, _ := s.takeOn("OnUpdateReviewCounts").(func(ctx context.Context, reviewID ulid.ULID) error)
	mustOn("OnUpdateReviewCounts", fn)
	return fn(ctx, reviewID)
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteReview")
	fn, _ := s.takeOn("OnDeleteReview").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteReview", fn)
	return fn(ctx, id)
}
