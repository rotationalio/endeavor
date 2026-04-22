package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Feedback Transaction methods
//===========================================================================

func (t *Tx) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	mustOn("OnListFeedback", t.OnListFeedback)
	return t.OnListFeedback(experimentID, page)
}

func (t *Tx) CreateFeedback(in *models.Feedback) error {
	mustOn("OnCreateFeedback", t.OnCreateFeedback)
	return t.OnCreateFeedback(in)
}

func (t *Tx) RetrieveFeedback(id ulid.ULID) (*models.Feedback, error) {
	mustOn("OnRetrieveFeedback", t.OnRetrieveFeedback)
	return t.OnRetrieveFeedback(id)
}

func (t *Tx) GenerationFeedback(generationID, userID ulid.ULID) (*models.Feedback, error) {
	mustOn("OnGenerationFeedback", t.OnGenerationFeedback)
	return t.OnGenerationFeedback(generationID, userID)
}

func (t *Tx) UpdateFeedback(in *models.Feedback) error {
	mustOn("OnUpdateFeedback", t.OnUpdateFeedback)
	return t.OnUpdateFeedback(in)
}

func (t *Tx) DeleteFeedback(id ulid.ULID) error {
	mustOn("OnDeleteFeedback", t.OnDeleteFeedback)
	return t.OnDeleteFeedback(id)
}

//===========================================================================
// Feedback Store methods
//===========================================================================

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	mustOn("OnListFeedback", s.OnListFeedback)
	return s.OnListFeedback(ctx, experimentID, page)
}

func (s *Store) CreateFeedback(ctx context.Context, in *models.Feedback) error {
	mustOn("OnCreateFeedback", s.OnCreateFeedback)
	return s.OnCreateFeedback(ctx, in)
}

func (s *Store) RetrieveFeedback(ctx context.Context, id ulid.ULID) (*models.Feedback, error) {
	mustOn("OnRetrieveFeedback", s.OnRetrieveFeedback)
	return s.OnRetrieveFeedback(ctx, id)
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error) {
	mustOn("OnGenerationFeedback", s.OnGenerationFeedback)
	return s.OnGenerationFeedback(ctx, generationID, userID)
}

func (s *Store) UpdateFeedback(ctx context.Context, in *models.Feedback) error {
	mustOn("OnUpdateFeedback", s.OnUpdateFeedback)
	return s.OnUpdateFeedback(ctx, in)
}

func (s *Store) DeleteFeedback(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteFeedback", s.OnDeleteFeedback)
	return s.OnDeleteFeedback(ctx, id)
}
