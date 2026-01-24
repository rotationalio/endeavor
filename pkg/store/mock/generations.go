package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generations Transaction Methods
//===========================================================================

func (t *Tx) ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	return nil, nil
}

func (t *Tx) CreateGeneration(*models.Generation) error {
	return nil
}

func (t *Tx) RetrieveGeneration(ulid.ULID) (*models.Generation, error) {
	return nil, nil
}

func (t *Tx) UpdateGeneration(*models.Generation) error {
	return nil
}

func (t *Tx) DeleteGeneration(ulid.ULID) error {
	return nil
}

//===========================================================================
// Generations Store Methods
//===========================================================================

func (s *Store) ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	return nil, nil
}

func (s *Store) CreateGeneration(context.Context, *models.Generation) error {
	return nil
}

func (s *Store) RetrieveGeneration(context.Context, ulid.ULID) (*models.Generation, error) {
	return nil, nil
}

func (s *Store) UpdateGeneration(context.Context, *models.Generation) error {
	return nil
}

func (s *Store) DeleteGeneration(context.Context, ulid.ULID) error {
	return nil
}
