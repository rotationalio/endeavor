package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// User Transaction methods
//===========================================================================

func (t *Tx) ListUsers(page *models.ULIDCursor) (*models.UserPage, error) {
	mustOn("OnListUsers", t.OnListUsers)
	return t.OnListUsers(page)
}

func (t *Tx) CreateUser(in *models.User) error {
	mustOn("OnCreateUser", t.OnCreateUser)
	return t.OnCreateUser(in)
}

func (t *Tx) UpdateUser(in *models.User) error {
	mustOn("OnUpdateUser", t.OnUpdateUser)
	return t.OnUpdateUser(in)
}

func (t *Tx) RetrieveUser(id ulid.ULID) (*models.User, error) {
	mustOn("OnRetrieveUser", t.OnRetrieveUser)
	return t.OnRetrieveUser(id)
}

func (t *Tx) DeleteUser(id ulid.ULID) error {
	mustOn("OnDeleteUser", t.OnDeleteUser)
	return t.OnDeleteUser(id)
}

func (t *Tx) ListUsersExcludingExperimentReviewers(experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error) {
	mustOn("OnListUsersExcludingExperimentReviewers", t.OnListUsersExcludingExperimentReviewers)
	return t.OnListUsersExcludingExperimentReviewers(experimentID, page)
}

//===========================================================================
// User Store methods
//===========================================================================

func (s *Store) ListUsers(ctx context.Context, page *models.ULIDCursor) (*models.UserPage, error) {
	mustOn("OnListUsers", s.OnListUsers)
	return s.OnListUsers(ctx, page)
}

func (s *Store) CreateUser(ctx context.Context, in *models.User) error {
	mustOn("OnCreateUser", s.OnCreateUser)
	return s.OnCreateUser(ctx, in)
}

func (s *Store) UpdateUser(ctx context.Context, in *models.User) error {
	mustOn("OnUpdateUser", s.OnUpdateUser)
	return s.OnUpdateUser(ctx, in)
}

func (s *Store) RetrieveUser(ctx context.Context, id ulid.ULID) (*models.User, error) {
	mustOn("OnRetrieveUser", s.OnRetrieveUser)
	return s.OnRetrieveUser(ctx, id)
}

func (s *Store) DeleteUser(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteUser", s.OnDeleteUser)
	return s.OnDeleteUser(ctx, id)
}

func (s *Store) ListUsersExcludingExperimentReviewers(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error) {
	mustOn("OnListUsersExcludingExperimentReviewers", s.OnListUsersExcludingExperimentReviewers)
	return s.OnListUsersExcludingExperimentReviewers(ctx, experimentID, page)
}
