package bolt

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Methods
//===========================================================================

func (t *Transaction) CreateReview(review *models.Review) error {
	return nil
}

func (s *Store) CreateReview(ctx context.Context, review *models.Review) error {
	return nil
}

func (t *Transaction) GetReview(id ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (s *Store) GetReview(ctx context.Context, id ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (t *Transaction) ListReviews(experimentID ulid.ULID, page *models.ULIDCursor) (*models.ReviewPage, error) {
	return nil, nil
}

func (s *Store) ListReviews(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.ReviewPage, error) {
	return nil, nil
}

func (t *Transaction) UpdateReview(review *models.Review) error {
	return nil
}

func (s *Store) UpdateReview(ctx context.Context, review *models.Review) error {
	return nil
}

func (t *Transaction) DeleteReview(id ulid.ULID) error {
	return nil
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) error {
	return nil
}

//===========================================================================
// Feedback Methods
//===========================================================================

func (t *Transaction) CreateFeedback(feedback *models.Feedback) error {
	return nil
}

func (s *Store) CreateFeedback(ctx context.Context, feedback *models.Feedback) error {
	return nil
}

func (t *Transaction) GetFeedback(id ulid.ULID) (*models.Feedback, error) {
	return nil, nil
}

func (s *Store) GetFeedback(ctx context.Context, id ulid.ULID) (*models.Feedback, error) {
	return nil, nil
}

func (t *Transaction) ListFeedback(generationID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	return nil, nil
}

func (s *Store) ListFeedback(ctx context.Context, generationID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	return nil, nil
}

func (t *Transaction) UpdateFeedback(feedback *models.Feedback) error {
	return nil
}

func (s *Store) UpdateFeedback(ctx context.Context, feedback *models.Feedback) error {
	return nil
}

func (t *Transaction) DeleteFeedback(id ulid.ULID) error {
	return nil
}

func (s *Store) DeleteFeedback(ctx context.Context, id ulid.ULID) error {
	return nil
}
