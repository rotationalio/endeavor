package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// User Transaction Methods
//===========================================================================

func (t *Tx) ListUsers(_ *models.ULIDCursor) (*models.UserPage, error) {
	return nil, nil
}

func (t *Tx) CreateUser(*models.User) error {
	return nil
}

func (t *Tx) UpdateUser(_ *models.User) error {
	return nil
}

func (t *Tx) RetrieveUser(ulid.ULID) (*models.User, error) {
	return nil, nil
}

func (t *Tx) DeleteUser(_ ulid.ULID) error {
	return nil
}

func (t *Tx) ListUsersExcludingExperimentReviewers(experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error) {
	return nil, nil
}

//===========================================================================
// User Store Methods
//===========================================================================

func (s *Store) ListUsers(_ context.Context, _ *models.ULIDCursor) (*models.UserPage, error) {
	return nil, nil
}

func (s *Store) CreateUser(_ context.Context, _ *models.User) error {
	return nil
}

func (s *Store) UpdateUser(_ context.Context, _ *models.User) error {
	return nil
}

func (s *Store) RetrieveUser(_ context.Context, _ ulid.ULID) (*models.User, error) {
	return nil, nil
}

func (s *Store) DeleteUser(_ context.Context, _ ulid.ULID) error {
	return nil
}

func (s *Store) ListUsersExcludingExperimentReviewers(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error) {
	return nil, nil
}
