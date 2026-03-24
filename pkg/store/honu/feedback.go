//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Feedback Transaction methods
//===========================================================================

func (t *Tx) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateFeedback(*models.Feedback) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveFeedback(ulid.ULID) (*models.Feedback, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) GenerationFeedback(generationID, userID ulid.ULID) (*models.Feedback, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateFeedback(*models.Feedback) error {
	return errors.ErrNotImplemented
}

func (t *Tx) UpdateReviewCounts(reviewID ulid.ULID) (err error) {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteFeedback(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Feedback Store methods
//===========================================================================

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateFeedback(context.Context, *models.Feedback) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveFeedback(context.Context, ulid.ULID) (*models.Feedback, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateFeedback(context.Context, *models.Feedback) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteFeedback(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
