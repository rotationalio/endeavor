package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

//===========================================================================
// UserStore
//===========================================================================

const (
	ListUsers      = "ListUsers"
	CreateUser     = "CreateUser"
	CreateUserAsIs = "CreateUserAsIs"
	RetrieveUser   = "RetrieveUser"
	UpdateUser     = "UpdateUser"
	DeleteUser     = "DeleteUser"
)

func (s *Store) ListUsers(filter filter.ListFilter) (tidal.Cursor[*models.User], error) {
	if s.OnListUsers != nil {
		s.calls[ListUsers]++
		return s.OnListUsers(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListUsers))
}

func (s *Store) CreateUser(user *models.User) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateUser != nil {
		s.calls[CreateUser]++
		return s.OnCreateUser(user)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateUser))
}

func (s *Store) CreateUserAsIs(user *models.User) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateUserAsIs != nil {
		s.calls[CreateUserAsIs]++
		return s.OnCreateUserAsIs(user)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateUserAsIs))
}

func (s *Store) RetrieveUser(id sql.NamedArg) (*models.User, error) {
	if s.OnRetrieveUser != nil {
		s.calls[RetrieveUser]++
		return s.OnRetrieveUser(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveUser))
}

func (s *Store) UpdateUser(user *models.User) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateUser != nil {
		s.calls[UpdateUser]++
		return s.OnUpdateUser(user)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateUser))
}

func (s *Store) DeleteUser(id sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteUser != nil {
		s.calls[DeleteUser]++
		return s.OnDeleteUser(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteUser))
}
