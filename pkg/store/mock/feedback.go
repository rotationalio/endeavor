package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Feedback Transaction methods
//===========================================================================

func (t *Tx) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	t.incCall("ListFeedback")
	mustOn("OnListFeedback", t.OnListFeedback)
	return t.OnListFeedback(experimentID, page)
}

func (t *Tx) ListEvaluations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	t.incCall("ListEvaluations")
	mustOn("OnListEvaluations", t.OnListEvaluations)
	return t.OnListEvaluations(experimentID, page)
}

func (t *Tx) ListEvaluationsSummary(experimentID ulid.ULID) ([]*models.EvaluationsSummary, error) {
	t.incCall("ListEvaluationsSummary")
	mustOn("OnListEvaluationsSummary", t.OnListEvaluationsSummary)
	return t.OnListEvaluationsSummary(experimentID)
}

func (t *Tx) CreateFeedback(in *models.Feedback) error {
	t.incCall("CreateFeedback")
	mustOn("OnCreateFeedback", t.OnCreateFeedback)
	return t.OnCreateFeedback(in)
}

func (t *Tx) RetrieveFeedback(id ulid.ULID) (*models.Feedback, error) {
	t.incCall("RetrieveFeedback")
	mustOn("OnRetrieveFeedback", t.OnRetrieveFeedback)
	return t.OnRetrieveFeedback(id)
}

func (t *Tx) GenerationFeedback(generationID, userID ulid.ULID) (*models.Feedback, error) {
	t.incCall("GenerationFeedback")
	mustOn("OnGenerationFeedback", t.OnGenerationFeedback)
	return t.OnGenerationFeedback(generationID, userID)
}

func (t *Tx) UpdateFeedback(in *models.Feedback) error {
	t.incCall("UpdateFeedback")
	mustOn("OnUpdateFeedback", t.OnUpdateFeedback)
	return t.OnUpdateFeedback(in)
}

func (t *Tx) DeleteFeedback(id ulid.ULID) error {
	t.incCall("DeleteFeedback")
	mustOn("OnDeleteFeedback", t.OnDeleteFeedback)
	return t.OnDeleteFeedback(id)
}

//===========================================================================
// Feedback Store methods
//===========================================================================

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	s.incCall("ListFeedback")
	fn, _ := s.takeOn("OnListFeedback").(func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error))
	mustOn("OnListFeedback", fn)
	return fn(ctx, experimentID, page)
}

func (s *Store) ListEvaluations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	s.incCall("ListEvaluations")
	fn, _ := s.takeOn("OnListEvaluations").(func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error))
	mustOn("OnListEvaluations", fn)
	return fn(ctx, experimentID, page)
}

func (s *Store) ListEvaluationsSummary(ctx context.Context, experimentID ulid.ULID) ([]*models.EvaluationsSummary, error) {
	s.incCall("ListEvaluationsSummary")
	fn, _ := s.takeOn("OnListEvaluationsSummary").(func(ctx context.Context, experimentID ulid.ULID) ([]*models.EvaluationsSummary, error))
	mustOn("OnListEvaluationsSummary", fn)
	return fn(ctx, experimentID)
}

func (s *Store) CreateFeedback(ctx context.Context, in *models.Feedback) error {
	s.incCall("CreateFeedback")
	fn, _ := s.takeOn("OnCreateFeedback").(func(context.Context, *models.Feedback) error)
	mustOn("OnCreateFeedback", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveFeedback(ctx context.Context, id ulid.ULID) (*models.Feedback, error) {
	s.incCall("RetrieveFeedback")
	fn, _ := s.takeOn("OnRetrieveFeedback").(func(context.Context, ulid.ULID) (*models.Feedback, error))
	mustOn("OnRetrieveFeedback", fn)
	return fn(ctx, id)
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error) {
	s.incCall("GenerationFeedback")
	fn, _ := s.takeOn("OnGenerationFeedback").(func(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error))
	mustOn("OnGenerationFeedback", fn)
	return fn(ctx, generationID, userID)
}

func (s *Store) UpdateFeedback(ctx context.Context, in *models.Feedback) error {
	s.incCall("UpdateFeedback")
	fn, _ := s.takeOn("OnUpdateFeedback").(func(context.Context, *models.Feedback) error)
	mustOn("OnUpdateFeedback", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteFeedback(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteFeedback")
	fn, _ := s.takeOn("OnDeleteFeedback").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteFeedback", fn)
	return fn(ctx, id)
}
