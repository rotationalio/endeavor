//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// User Transaction Methods
//===========================================================================

func (t *Tx) ListUsers(_ *models.ULIDCursor) (*models.UserPage, error) {
	return nil, nil
}

func (t *Tx) CreateUser(*models.User) error {
	return errors.ErrNotImplemented
}

func (t *Tx) UpdateUser(_ *models.User) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveUser(ulid.ULID) (*models.User, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) DeleteUser(_ ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// User Store Methods
//===========================================================================

func (s *Store) ListUsers(_ context.Context, _ *models.ULIDCursor) (*models.UserPage, error) {
	return nil, nil
}

func (s *Store) CreateUser(_ context.Context, _ *models.User) error {
	return errors.ErrNotImplemented
}

func (s *Store) UpdateUser(_ context.Context, _ *models.User) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveUser(_ context.Context, _ ulid.ULID) (*models.User, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) DeleteUser(_ context.Context, _ ulid.ULID) error {
	return errors.ErrNotImplemented
}
