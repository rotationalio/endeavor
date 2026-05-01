package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Generation Transaction methods
//===========================================================================

func (t *Tx) ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	t.incCall("ListGenerations")
	mustOn("OnListGenerations", t.OnListGenerations)
	return t.OnListGenerations(experimentID, page)
}

func (t *Tx) CreateGeneration(in *models.Generation) error {
	t.incCall("CreateGeneration")
	mustOn("OnCreateGeneration", t.OnCreateGeneration)
	return t.OnCreateGeneration(in)
}

func (t *Tx) RetrieveGeneration(id ulid.ULID) (*models.Generation, error) {
	t.incCall("RetrieveGeneration")
	mustOn("OnRetrieveGeneration", t.OnRetrieveGeneration)
	return t.OnRetrieveGeneration(id)
}

func (t *Tx) UpdateGeneration(in *models.Generation) error {
	t.incCall("UpdateGeneration")
	mustOn("OnUpdateGeneration", t.OnUpdateGeneration)
	return t.OnUpdateGeneration(in)
}

func (t *Tx) DeleteGeneration(id ulid.ULID) error {
	t.incCall("DeleteGeneration")
	mustOn("OnDeleteGeneration", t.OnDeleteGeneration)
	return t.OnDeleteGeneration(id)
}

//===========================================================================
// Generation Store methods
//===========================================================================

func (s *Store) ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	s.incCall("ListGenerations")
	fn, _ := s.takeOn("OnListGenerations").(func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error))
	mustOn("OnListGenerations", fn)
	return fn(ctx, experimentID, page)
}

func (s *Store) CreateGeneration(ctx context.Context, in *models.Generation) error {
	s.incCall("CreateGeneration")
	fn, _ := s.takeOn("OnCreateGeneration").(func(context.Context, *models.Generation) error)
	mustOn("OnCreateGeneration", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveGeneration(ctx context.Context, id ulid.ULID) (*models.Generation, error) {
	s.incCall("RetrieveGeneration")
	fn, _ := s.takeOn("OnRetrieveGeneration").(func(context.Context, ulid.ULID) (*models.Generation, error))
	mustOn("OnRetrieveGeneration", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateGeneration(ctx context.Context, in *models.Generation) error {
	s.incCall("UpdateGeneration")
	fn, _ := s.takeOn("OnUpdateGeneration").(func(context.Context, *models.Generation) error)
	mustOn("OnUpdateGeneration", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteGeneration")
	fn, _ := s.takeOn("OnDeleteGeneration").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteGeneration", fn)
	return fn(ctx, id)
}
