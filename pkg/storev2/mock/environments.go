package mock

import (
	"database/sql"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// EnvironmentStore
//===========================================================================

const (
	ListEnvironments    = "ListEnvironments"
	CreateEnvironment   = "CreateEnvironment"
	RetrieveEnvironment = "RetrieveEnvironment"
	UpdateEnvironment   = "UpdateEnvironment"
	DeleteEnvironment   = "DeleteEnvironment"
)

func (s *Store) ListEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.Environment], error) {
	if s.OnListEnvironments != nil {
		s.calls[ListEnvironments]++
		return s.OnListEnvironments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListEnvironments))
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

func (s *Store) RetrieveEnvironment(id ulid.ULID) (*models.Environment, error) {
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

func (s *Store) DeleteEnvironment(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteEnvironment != nil {
		s.calls[DeleteEnvironment]++
		return s.OnDeleteEnvironment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteEnvironment))
}

