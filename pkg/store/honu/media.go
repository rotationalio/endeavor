package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Media Transaction Methods
//===========================================================================

func (t *Tx) ListMedia(*models.MediaListFilters, *models.ULIDCursor) (*models.MediaPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateMedia(*models.Media) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveMedia(ulid.ULID) (*models.Media, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateMedia(*models.Media) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteMedia(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Media Store Methods
//===========================================================================

func (s *Store) ListMedia(context.Context, *models.MediaListFilters, *models.ULIDCursor) (*models.MediaPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateMedia(context.Context, *models.Media) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveMedia(context.Context, ulid.ULID) (*models.Media, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateMedia(context.Context, *models.Media) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteMedia(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
