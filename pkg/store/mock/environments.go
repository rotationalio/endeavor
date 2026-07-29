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
	EnsureEnvironment   = "EnsureEnvironment"
	ListEnvironments    = "ListEnvironments"
	CreateEnvironment   = "CreateEnvironment"
	EnvironmentExists   = "EnvironmentExists"
	RetrieveEnvironment = "RetrieveEnvironment"
	UpdateEnvironment   = "UpdateEnvironment"
	DeleteEnvironment   = "DeleteEnvironment"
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

//===========================================================================
// TaskEnvironmentStore
//===========================================================================

const (
	ListTaskEnvironments    = "ListTaskEnvironments"
	CreateTaskEnvironment   = "CreateTaskEnvironment"
	RetrieveTaskEnvironment = "RetrieveTaskEnvironment"
	UpdateTaskEnvironment   = "UpdateTaskEnvironment"
	DeleteTaskEnvironment   = "DeleteTaskEnvironment"
)

func (s *Store) ListTaskEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.TaskEnvironment], error) {
	if s.OnListTaskEnvironments != nil {
		s.calls[ListTaskEnvironments]++
		return s.OnListTaskEnvironments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTaskEnvironments))
}

func (s *Store) CreateTaskEnvironment(row *models.TaskEnvironment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTaskEnvironment != nil {
		s.calls[CreateTaskEnvironment]++
		return s.OnCreateTaskEnvironment(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTaskEnvironment))
}

func (s *Store) RetrieveTaskEnvironment(taskVersionID, environmentID ulid.ULID) (*models.TaskEnvironment, error) {
	if s.OnRetrieveTaskEnvironment != nil {
		s.calls[RetrieveTaskEnvironment]++
		return s.OnRetrieveTaskEnvironment(taskVersionID, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTaskEnvironment))
}

func (s *Store) UpdateTaskEnvironment(row *models.TaskEnvironment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTaskEnvironment != nil {
		s.calls[UpdateTaskEnvironment]++
		return s.OnUpdateTaskEnvironment(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTaskEnvironment))
}

func (s *Store) DeleteTaskEnvironment(taskVersionID, environmentID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTaskEnvironment != nil {
		s.calls[DeleteTaskEnvironment]++
		return s.OnDeleteTaskEnvironment(taskVersionID, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTaskEnvironment))
}
