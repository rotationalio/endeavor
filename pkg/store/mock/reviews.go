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
	return nil, nil
}

func (t *Tx) CreateReview(*models.Review) error {
	return nil
}

func (t *Tx) RetrieveReview(ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (t *Tx) LookupReview(experimentID ulid.ULID, userID ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (t *Tx) UpdateReview(*models.Review) error {
	return nil
}

func (t *Tx) DeleteReview(ulid.ULID) error {
	return nil
}

//===========================================================================
// Review Store methods
//===========================================================================

func (s *Store) ListReviews(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error) {
	return nil, nil
}

func (s *Store) CreateReview(context.Context, *models.Review) error {
	return nil
}

func (s *Store) RetrieveReview(context.Context, ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (s *Store) LookupReview(ctx context.Context, experimentID ulid.ULID, userID ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (s *Store) UpdateReview(context.Context, *models.Review) error {
	return nil
}

func (s *Store) DeleteReview(context.Context, ulid.ULID) error {
	return nil
}
