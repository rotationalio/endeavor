package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Media Transaction methods
//===========================================================================

func (t *Tx) ListMedia(page *models.MediaCursor) (*models.MediaPage, error) {
	mustOn("OnListMedia", t.OnListMedia)
	return t.OnListMedia(page)
}

func (t *Tx) CreateMedia(in *models.Media) error {
	mustOn("OnCreateMedia", t.OnCreateMedia)
	return t.OnCreateMedia(in)
}

func (t *Tx) RetrieveMedia(id ulid.ULID) (*models.Media, error) {
	mustOn("OnRetrieveMedia", t.OnRetrieveMedia)
	return t.OnRetrieveMedia(id)
}

func (t *Tx) UpdateMedia(in *models.Media) error {
	mustOn("OnUpdateMedia", t.OnUpdateMedia)
	return t.OnUpdateMedia(in)
}

func (t *Tx) DeleteMedia(id ulid.ULID) error {
	mustOn("OnDeleteMedia", t.OnDeleteMedia)
	return t.OnDeleteMedia(id)
}

//===========================================================================
// Media Store methods
//===========================================================================

func (s *Store) ListMedia(ctx context.Context, page *models.MediaCursor) (*models.MediaPage, error) {
	mustOn("OnListMedia", s.OnListMedia)
	return s.OnListMedia(ctx, page)
}

func (s *Store) CreateMedia(ctx context.Context, in *models.Media) error {
	mustOn("OnCreateMedia", s.OnCreateMedia)
	return s.OnCreateMedia(ctx, in)
}

func (s *Store) RetrieveMedia(ctx context.Context, id ulid.ULID) (*models.Media, error) {
	mustOn("OnRetrieveMedia", s.OnRetrieveMedia)
	return s.OnRetrieveMedia(ctx, id)
}

func (s *Store) UpdateMedia(ctx context.Context, in *models.Media) error {
	mustOn("OnUpdateMedia", s.OnUpdateMedia)
	return s.OnUpdateMedia(ctx, in)
}

func (s *Store) DeleteMedia(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteMedia", s.OnDeleteMedia)
	return s.OnDeleteMedia(ctx, id)
}
