package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// User Transaction methods
//===========================================================================

func (t *Tx) ListUsers(page *models.ULIDCursor) (*models.UserPage, error) {
	t.incCall("ListUsers")
	mustOn("OnListUsers", t.OnListUsers)
	return t.OnListUsers(page)
}

func (t *Tx) CreateUser(in *models.User) error {
	t.incCall("CreateUser")
	mustOn("OnCreateUser", t.OnCreateUser)
	return t.OnCreateUser(in)
}

func (t *Tx) UpdateUser(in *models.User) error {
	t.incCall("UpdateUser")
	mustOn("OnUpdateUser", t.OnUpdateUser)
	return t.OnUpdateUser(in)
}

func (t *Tx) RetrieveUser(id ulid.ULID) (*models.User, error) {
	t.incCall("RetrieveUser")
	mustOn("OnRetrieveUser", t.OnRetrieveUser)
	return t.OnRetrieveUser(id)
}

func (t *Tx) DeleteUser(id ulid.ULID) error {
	t.incCall("DeleteUser")
	mustOn("OnDeleteUser", t.OnDeleteUser)
	return t.OnDeleteUser(id)
}

func (t *Tx) ListUsersExcludingExperimentReviewers(experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error) {
	t.incCall("ListUsersExcludingExperimentReviewers")
	mustOn("OnListUsersExcludingExperimentReviewers", t.OnListUsersExcludingExperimentReviewers)
	return t.OnListUsersExcludingExperimentReviewers(experimentID, page)
}

//===========================================================================
// User Store methods
//===========================================================================

func (s *Store) ListUsers(ctx context.Context, page *models.ULIDCursor) (*models.UserPage, error) {
	s.incCall("ListUsers")
	fn, _ := s.takeOn("OnListUsers").(func(ctx context.Context, page *models.ULIDCursor) (*models.UserPage, error))
	mustOn("OnListUsers", fn)
	return fn(ctx, page)
}

func (s *Store) CreateUser(ctx context.Context, in *models.User) error {
	s.incCall("CreateUser")
	fn, _ := s.takeOn("OnCreateUser").(func(context.Context, *models.User) error)
	mustOn("OnCreateUser", fn)
	return fn(ctx, in)
}

func (s *Store) UpdateUser(ctx context.Context, in *models.User) error {
	s.incCall("UpdateUser")
	fn, _ := s.takeOn("OnUpdateUser").(func(context.Context, *models.User) error)
	mustOn("OnUpdateUser", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveUser(ctx context.Context, id ulid.ULID) (*models.User, error) {
	s.incCall("RetrieveUser")
	fn, _ := s.takeOn("OnRetrieveUser").(func(context.Context, ulid.ULID) (*models.User, error))
	mustOn("OnRetrieveUser", fn)
	return fn(ctx, id)
}

func (s *Store) DeleteUser(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteUser")
	fn, _ := s.takeOn("OnDeleteUser").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteUser", fn)
	return fn(ctx, id)
}

func (s *Store) ListUsersExcludingExperimentReviewers(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error) {
	s.incCall("ListUsersExcludingExperimentReviewers")
	fn, _ := s.takeOn("OnListUsersExcludingExperimentReviewers").(func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error))
	mustOn("OnListUsersExcludingExperimentReviewers", fn)
	return fn(ctx, experimentID, page)
}
