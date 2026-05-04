package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Media Transaction methods
//===========================================================================

func (t *Tx) ListMedia(page *models.MediaCursor) (*models.MediaPage, error) {
	t.incCall("ListMedia")
	mustOn("OnListMedia", t.OnListMedia)
	return t.OnListMedia(page)
}

func (t *Tx) CreateMedia(in *models.Media) error {
	t.incCall("CreateMedia")
	mustOn("OnCreateMedia", t.OnCreateMedia)
	return t.OnCreateMedia(in)
}

func (t *Tx) RetrieveMedia(id ulid.ULID) (*models.Media, error) {
	t.incCall("RetrieveMedia")
	mustOn("OnRetrieveMedia", t.OnRetrieveMedia)
	return t.OnRetrieveMedia(id)
}

func (t *Tx) UpdateMedia(in *models.Media) error {
	t.incCall("UpdateMedia")
	mustOn("OnUpdateMedia", t.OnUpdateMedia)
	return t.OnUpdateMedia(in)
}

func (t *Tx) DeleteMedia(id ulid.ULID) error {
	t.incCall("DeleteMedia")
	mustOn("OnDeleteMedia", t.OnDeleteMedia)
	return t.OnDeleteMedia(id)
}

//===========================================================================
// Media Store methods
//===========================================================================

func (s *Store) ListMedia(ctx context.Context, page *models.MediaCursor) (*models.MediaPage, error) {
	s.incCall("ListMedia")
	fn, _ := s.takeOn("OnListMedia").(func(ctx context.Context, page *models.MediaCursor) (*models.MediaPage, error))
	mustOn("OnListMedia", fn)
	return fn(ctx, page)
}

func (s *Store) CreateMedia(ctx context.Context, in *models.Media) error {
	s.incCall("CreateMedia")
	fn, _ := s.takeOn("OnCreateMedia").(func(context.Context, *models.Media) error)
	mustOn("OnCreateMedia", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveMedia(ctx context.Context, id ulid.ULID) (*models.Media, error) {
	s.incCall("RetrieveMedia")
	fn, _ := s.takeOn("OnRetrieveMedia").(func(context.Context, ulid.ULID) (*models.Media, error))
	mustOn("OnRetrieveMedia", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateMedia(ctx context.Context, in *models.Media) error {
	s.incCall("UpdateMedia")
	fn, _ := s.takeOn("OnUpdateMedia").(func(context.Context, *models.Media) error)
	mustOn("OnUpdateMedia", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteMedia(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteMedia")
	fn, _ := s.takeOn("OnDeleteMedia").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteMedia", fn)
	return fn(ctx, id)
}
