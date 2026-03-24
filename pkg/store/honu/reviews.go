//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Transaction methods
//===========================================================================

func (t *Tx) ListReviews(page *models.ReviewCursor) (*models.ReviewPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateReview(*models.Review) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveReview(ulid.ULID) (*models.Review, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) LookupReview(experimentID ulid.ULID, userID ulid.ULID) (*models.Review, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateReview(*models.Review) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteReview(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Review Store methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateReview(context.Context, *models.Review) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveReview(context.Context, ulid.ULID) (*models.Review, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) LookupReview(ctx context.Context, experimentID ulid.ULID, userID ulid.ULID) (*models.Review, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateReview(context.Context, *models.Review) error {
	return errors.ErrNotImplemented
}

func (s *Store) UpdateReviewCounts(ctx context.Context, reviewID ulid.ULID) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteReview(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
