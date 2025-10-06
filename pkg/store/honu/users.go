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

func (t *Tx) CreateUser(*models.User) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveUser(ulid.ULID) (*models.User, error) {
	return nil, errors.ErrNotImplemented
}

//===========================================================================
// User Store Methods
//===========================================================================

func (s *Store) CreateUser(_ context.Context, _ *models.User) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveUser(_ context.Context, _ ulid.ULID) (*models.User, error) {
	return nil, errors.ErrNotImplemented
}
