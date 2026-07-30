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
// DeployedTaskStore
//===========================================================================

const (
	ListDeployedTasks    = "ListDeployedTasks"
	CreateDeployedTask   = "CreateDeployedTask"
	LatestDeployedTask   = "LatestDeployedTask"
	RetrieveDeployedTask = "RetrieveDeployedTask"
	UpdateDeployedTask   = "UpdateDeployedTask"
	DeleteDeployedTask   = "DeleteDeployedTask"
)

func (s *Store) ListDeployedTasks(filter filter.ListFilter) (tidal.Cursor[*models.DeployedTask], error) {
	if s.OnListDeployedTasks != nil {
		s.calls[ListDeployedTasks]++
		return s.OnListDeployedTasks(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListDeployedTasks))
}

func (s *Store) CreateDeployedTask(row *models.DeployedTask) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateDeployedTask != nil {
		s.calls[CreateDeployedTask]++
		return s.OnCreateDeployedTask(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateDeployedTask))
}

func (s *Store) LatestDeployedTask(taskULIDorSlug sql.NamedArg, environmentID ulid.ULID) (*models.DeployedTask, error) {
	if s.OnLatestDeployedTask != nil {
		s.calls[LatestDeployedTask]++
		return s.OnLatestDeployedTask(taskULIDorSlug, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", LatestDeployedTask))
}

func (s *Store) RetrieveDeployedTask(taskVersionID, environmentID ulid.ULID) (*models.DeployedTask, error) {
	if s.OnRetrieveDeployedTask != nil {
		s.calls[RetrieveDeployedTask]++
		return s.OnRetrieveDeployedTask(taskVersionID, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveDeployedTask))
}

func (s *Store) UpdateDeployedTask(row *models.DeployedTask) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateDeployedTask != nil {
		s.calls[UpdateDeployedTask]++
		return s.OnUpdateDeployedTask(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateDeployedTask))
}

func (s *Store) DeleteDeployedTask(taskVersionID, environmentID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteDeployedTask != nil {
		s.calls[DeleteDeployedTask]++
		return s.OnDeleteDeployedTask(taskVersionID, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteDeployedTask))
}
