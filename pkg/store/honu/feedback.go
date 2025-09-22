package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Methods
//===========================================================================

func (t *Transaction) CreateReview(in *models.Review) (err error) {
	return nil
}

func (s *Store) CreateReview(ctx context.Context, in *models.Review) (err error) {
	return nil
}

func (t *Transaction) GetReview(id ulid.ULID) (out *models.Review, err error) {
	return nil, nil
}

func (s *Store) GetReview(ctx context.Context, id ulid.ULID) (out *models.Review, err error) {
	return nil, nil
}

func (t *Transaction) ListReviews(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.ReviewPage, err error) {
	return nil, nil
}

func (s *Store) ListReviews(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.ReviewPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateReview(in *models.Review) (err error) {
	return nil
}

func (s *Store) UpdateReview(ctx context.Context, in *models.Review) (err error) {
	return nil
}

func (t *Transaction) DeleteReview(id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

//===========================================================================
// Feedback Methods
//===========================================================================

func (t *Transaction) CreateFeedback(in *models.Feedback) (err error) {
	return nil
}

func (s *Store) CreateFeedback(ctx context.Context, in *models.Feedback) (err error) {
	return nil
}

func (t *Transaction) GetFeedback(id ulid.ULID) (out *models.Feedback, err error) {
	return nil, nil
}

func (s *Store) GetFeedback(ctx context.Context, id ulid.ULID) (out *models.Feedback, err error) {
	return nil, nil
}

func (t *Transaction) GenerationFeedback(generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	return nil, nil
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	return nil, nil
}

func (t *Transaction) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	return nil, nil
}

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateFeedback(in *models.Feedback) (err error) {
	return nil
}

func (s *Store) UpdateFeedback(ctx context.Context, in *models.Feedback) (err error) {
	return nil
}

func (t *Transaction) DeleteFeedback(id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteFeedback(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
