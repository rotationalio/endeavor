package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateGeneration(ctx context.Context, in *models.Generation) (err error) {
	return nil
}

func (s *Store) CreateGeneration(ctx context.Context, in *models.Generation) (err error) {
	return nil
}

func (t *Transaction) GetGeneration(ctx context.Context, id ulid.ULID) (out *models.Generation, err error) {
	return nil, nil
}

func (s *Store) GetGeneration(ctx context.Context, id ulid.ULID) (out *models.Generation, err error) {
	return nil, nil
}

func (t *Transaction) ListGenerations(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
	return nil, nil
}

func (s *Store) ListGenerations(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateGeneration(ctx context.Context, in *models.Generation) (err error) {
	return nil
}

func (s *Store) UpdateGeneration(ctx context.Context, in *models.Generation) (err error) {
	return nil
}

func (t *Transaction) DeleteGeneration(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

//===========================================================================
// Generation Review Notes
//===========================================================================

func (t *Transaction) CreateGenerationComment(id ulid.ULID, comment *models.Comment) (err error) {
	return nil
}

func (s *Store) CreateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) (err error) {
	return nil
}

func (t *Transaction) UpdateGenerationComment(id ulid.ULID, comment *models.Comment) (err error) {
	return nil
}

func (s *Store) UpdateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) (err error) {
	return nil
}

func (t *Transaction) DeleteGenerationComment(id ulid.ULID, commentID ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteGenerationComment(ctx context.Context, generationID, commentID ulid.ULID) (err error) {
	return nil
}
