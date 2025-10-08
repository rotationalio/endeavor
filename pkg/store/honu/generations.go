package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generations Transaction Methods
//===========================================================================

func (t *Tx) ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) GenerationIDs(experimentID ulid.ULID) ([]ulid.ULID, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateGeneration(*models.Generation) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveGeneration(ulid.ULID) (*models.Generation, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateGeneration(*models.Generation) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteGeneration(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Generation Comments Transaction Methods
//===========================================================================

func (t *Tx) ListGenerationComments(generationID ulid.ULID, page *models.ULIDCursor) (*models.CommentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) RetrieveGenerationComment(commentID ulid.ULID) (*models.Comment, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateGenerationComment(generationID ulid.ULID, comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (t *Tx) UpdateGenerationComment(generationID ulid.ULID, comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteGenerationComment(generationID, commentID ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Generations Store Methods
//===========================================================================

func (s *Store) ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) GenerationIDs(ctx context.Context, experimentID ulid.ULID) ([]ulid.ULID, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateGeneration(context.Context, *models.Generation) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveGeneration(context.Context, ulid.ULID) (*models.Generation, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateGeneration(context.Context, *models.Generation) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteGeneration(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Generation Comments Store Methods
//===========================================================================

func (s *Store) ListGenerationComments(ctx context.Context, generationID ulid.ULID, page *models.ULIDCursor) (*models.CommentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) RetrieveGenerationComment(ctx context.Context, commentID ulid.ULID) (*models.Comment, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (s *Store) UpdateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteGenerationComment(ctx context.Context, generationID, commentID ulid.ULID) error {
	return errors.ErrNotImplemented
}
