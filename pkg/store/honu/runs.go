package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction Methods
//===========================================================================

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateRun(*models.Run) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveRun(ulid.ULID) (*models.Run, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateRun(*models.Run) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteRun(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Runs Store Methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateRun(context.Context, *models.Run) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveRun(context.Context, ulid.ULID) (*models.Run, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateRun(context.Context, *models.Run) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteRun(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
