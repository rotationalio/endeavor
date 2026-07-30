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
// TaskVersionStore
//===========================================================================

const (
	ListTaskVersions          = "ListTaskVersions"
	ListVersionsForTask       = "ListVersionsForTask"
	CreateTaskVersion         = "CreateTaskVersion"
	RetrieveLatestTaskVersion = "RetrieveLatestTaskVersion"
	RetrieveVersionForTask    = "RetrieveVersionForTask"
	RetrieveTaskVersion       = "RetrieveTaskVersion"
	UpdateTaskVersion         = "UpdateTaskVersion"
	DeleteTaskVersion         = "DeleteTaskVersion"
)

func (s *Store) ListTaskVersions(filter filter.ListFilter) (tidal.Cursor[*models.TaskVersion], error) {
	if s.OnListTaskVersions != nil {
		s.calls[ListTaskVersions]++
		return s.OnListTaskVersions(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTaskVersions))
}

func (s *Store) ListVersionsForTask(taskIDorSlug sql.NamedArg, filter *filter.Filter) (tidal.Cursor[*models.TaskVersion], error) {
	if s.OnListVersionsForTask != nil {
		s.calls[ListVersionsForTask]++
		return s.OnListVersionsForTask(taskIDorSlug, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListVersionsForTask))
}

func (s *Store) CreateTaskVersion(taskVersion *models.TaskVersion) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTaskVersion != nil {
		s.calls[CreateTaskVersion]++
		return s.OnCreateTaskVersion(taskVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTaskVersion))
}

func (s *Store) RetrieveTaskVersion(id ulid.ULID) (*models.TaskVersion, error) {
	if s.OnRetrieveTaskVersion != nil {
		s.calls[RetrieveTaskVersion]++
		return s.OnRetrieveTaskVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTaskVersion))
}

func (s *Store) UpdateTaskVersion(taskVersion *models.TaskVersion) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTaskVersion != nil {
		s.calls[UpdateTaskVersion]++
		return s.OnUpdateTaskVersion(taskVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTaskVersion))
}

func (s *Store) DeleteTaskVersion(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTaskVersion != nil {
		s.calls[DeleteTaskVersion]++
		return s.OnDeleteTaskVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTaskVersion))
}
