package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generation Transaction methods
//===========================================================================

func (t *Tx) ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	mustOn("OnListGenerations", t.OnListGenerations)
	return t.OnListGenerations(experimentID, page)
}

func (t *Tx) CreateGeneration(in *models.Generation) error {
	mustOn("OnCreateGeneration", t.OnCreateGeneration)
	return t.OnCreateGeneration(in)
}

func (t *Tx) RetrieveGeneration(id ulid.ULID) (*models.Generation, error) {
	mustOn("OnRetrieveGeneration", t.OnRetrieveGeneration)
	return t.OnRetrieveGeneration(id)
}

func (t *Tx) UpdateGeneration(in *models.Generation) error {
	mustOn("OnUpdateGeneration", t.OnUpdateGeneration)
	return t.OnUpdateGeneration(in)
}

func (t *Tx) DeleteGeneration(id ulid.ULID) error {
	mustOn("OnDeleteGeneration", t.OnDeleteGeneration)
	return t.OnDeleteGeneration(id)
}

//===========================================================================
// Generation Store methods
//===========================================================================

func (s *Store) ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	mustOn("OnListGenerations", s.OnListGenerations)
	return s.OnListGenerations(ctx, experimentID, page)
}

func (s *Store) CreateGeneration(ctx context.Context, in *models.Generation) error {
	mustOn("OnCreateGeneration", s.OnCreateGeneration)
	return s.OnCreateGeneration(ctx, in)
}

func (s *Store) RetrieveGeneration(ctx context.Context, id ulid.ULID) (*models.Generation, error) {
	mustOn("OnRetrieveGeneration", s.OnRetrieveGeneration)
	return s.OnRetrieveGeneration(ctx, id)
}

func (s *Store) UpdateGeneration(ctx context.Context, in *models.Generation) error {
	mustOn("OnUpdateGeneration", s.OnUpdateGeneration)
	return s.OnUpdateGeneration(ctx, in)
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteGeneration", s.OnDeleteGeneration)
	return s.OnDeleteGeneration(ctx, id)
}
