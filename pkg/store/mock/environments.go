package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// EnvironmentStore
//===========================================================================

const (
	EnsureEnvironment          = "EnsureEnvironment"
	ListEnvironments           = "ListEnvironments"
	ListModelEnvironments      = "ListModelEnvironments"
	CreateEnvironment          = "CreateEnvironment"
	EnvironmentExists          = "EnvironmentExists"
	SetDefaultEnvironment      = "SetDefaultEnvironment"
	RetrieveDefaultEnvironment = "RetrieveDefaultEnvironment"
	RetrieveEnvironment        = "RetrieveEnvironment"
	UpdateEnvironment          = "UpdateEnvironment"
	DeleteEnvironment          = "DeleteEnvironment"
)

func (s *Store) EnsureEnvironment() error {
	if s.OnEnsureEnvironment != nil {
		s.calls[EnsureEnvironment]++
		return s.OnEnsureEnvironment()
	}
	panic(errors.Fmt("%s callback is not mocked", EnsureEnvironment))
}

func (s *Store) ListEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.Environment], error) {
	if s.OnListEnvironments != nil {
		s.calls[ListEnvironments]++
		return s.OnListEnvironments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListEnvironments))
}

func (s *Store) ListModelEnvironments(modelID ulid.ULID) (tidal.Cursor[*models.Environment], error) {
	if s.OnListModelEnvironments != nil {
		s.calls[ListModelEnvironments]++
		return s.OnListModelEnvironments(modelID)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModelEnvironments))
}

func (s *Store) CreateEnvironment(environment *models.Environment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateEnvironment != nil {
		s.calls[CreateEnvironment]++
		return s.OnCreateEnvironment(environment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateEnvironment))
}

func (s *Store) EnvironmentExists(id sql.NamedArg) (ulid.ULID, error) {
	if s.OnEnvironmentExists != nil {
		s.calls[EnvironmentExists]++
		return s.OnEnvironmentExists(id)
	}
	panic(errors.Fmt("%s callback is not mocked", EnvironmentExists))
}

func (s *Store) SetDefaultEnvironment(id sql.NamedArg) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnSetDefaultEnvironment != nil {
		s.calls[SetDefaultEnvironment]++
		return s.OnSetDefaultEnvironment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", SetDefaultEnvironment))
}

func (s *Store) RetrieveDefaultEnvironment() (*models.Environment, error) {
	if s.OnRetrieveDefaultEnvironment != nil {
		s.calls[RetrieveDefaultEnvironment]++
		return s.OnRetrieveDefaultEnvironment()
	}
	return nil, errors.ErrNoDefaultEnvironment
}

func (s *Store) RetrieveEnvironment(id sql.NamedArg) (*models.Environment, error) {
	if s.OnRetrieveEnvironment != nil {
		s.calls[RetrieveEnvironment]++
		return s.OnRetrieveEnvironment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveEnvironment))
}

func (s *Store) UpdateEnvironment(environment *models.Environment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateEnvironment != nil {
		s.calls[UpdateEnvironment]++
		return s.OnUpdateEnvironment(environment)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateEnvironment))
}

func (s *Store) DeleteEnvironment(id sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteEnvironment != nil {
		s.calls[DeleteEnvironment]++
		return s.OnDeleteEnvironment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteEnvironment))
}
