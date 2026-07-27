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
// TaskStore
//===========================================================================

const (
	ListTasks                = "ListTasks"
	CreateTask               = "CreateTask"
	TaskExists               = "TaskExists"
	RetrieveTask             = "RetrieveTask"
	UpdateTask               = "UpdateTask"
	DeleteTask               = "DeleteTask"
	VerifyAndUpdateTaskState = "VerifyAndUpdateTaskState"
	NextExperimentName       = "NextExperimentName"
	CreateCompassAgentTasks  = "CreateCompassAgentTasks"
)

func (s *Store) ListTasks(filter filter.ListFilter) (tidal.Cursor[*models.Task], error) {
	if s.OnListTasks != nil {
		s.calls[ListTasks]++
		return s.OnListTasks(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTasks))
}

func (s *Store) CreateTask(task *models.Task) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTask != nil {
		s.calls[CreateTask]++
		return s.OnCreateTask(task)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTask))
}

func (s *Store) TaskExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnTaskExists != nil {
		s.calls[TaskExists]++
		return s.OnTaskExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", TaskExists))
}

func (s *Store) RetrieveTask(arg sql.NamedArg) (*models.Task, error) {
	if s.OnRetrieveTask != nil {
		s.calls[RetrieveTask]++
		return s.OnRetrieveTask(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTask))
}

func (s *Store) UpdateTask(task *models.Task) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTask != nil {
		s.calls[UpdateTask]++
		return s.OnUpdateTask(task)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTask))
}

func (s *Store) DeleteTask(arg sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTask != nil {
		s.calls[DeleteTask]++
		return s.OnDeleteTask(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTask))
}

func (s *Store) VerifyAndUpdateTaskState(taskID ulid.ULID) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnVerifyAndUpdateTaskState != nil {
		s.calls[VerifyAndUpdateTaskState]++
		return s.OnVerifyAndUpdateTaskState(taskID)
	}
	panic(errors.Fmt("%s callback is not mocked", VerifyAndUpdateTaskState))
}

func (s *Store) NextExperimentName(arg sql.NamedArg) (string, error) {
	if s.OnNextExperimentName != nil {
		s.calls[NextExperimentName]++
		return s.OnNextExperimentName(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", NextExperimentName))
}

func (s *Store) CreateCompassAgentTasks(tasks []*models.Task) ([]*models.Task, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateCompassAgentTasks != nil {
		s.calls[CreateCompassAgentTasks]++
		return s.OnCreateCompassAgentTasks(tasks)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateCompassAgentTasks))
}
