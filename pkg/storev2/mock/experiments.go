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
// ExperimentStore
//===========================================================================

const (
	ListExperiments    = "ListExperiments"
	CreateExperiment   = "CreateExperiment"
	ExperimentExists   = "ExperimentExists"
	RetrieveExperiment = "RetrieveExperiment"
	UpdateExperiment   = "UpdateExperiment"
	DeleteExperiment   = "DeleteExperiment"
)

func (s *Store) ListExperiments(filter filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
	if s.OnListExperiments != nil {
		s.calls[ListExperiments]++
		return s.OnListExperiments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListExperiments))
}

func (s *Store) CreateExperiment(experiment *models.Experiment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateExperiment != nil {
		s.calls[CreateExperiment]++
		return s.OnCreateExperiment(experiment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperiment))
}

func (s *Store) ExperimentExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnExperimentExists != nil {
		s.calls[ExperimentExists]++
		return s.OnExperimentExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", ExperimentExists))
}

func (s *Store) RetrieveExperiment(arg sql.NamedArg) (*models.Experiment, error) {
	if s.OnRetrieveExperiment != nil {
		s.calls[RetrieveExperiment]++
		return s.OnRetrieveExperiment(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveExperiment))
}

func (s *Store) UpdateExperiment(experiment *models.Experiment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateExperiment != nil {
		s.calls[UpdateExperiment]++
		return s.OnUpdateExperiment(experiment)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateExperiment))
}

func (s *Store) DeleteExperiment(arg sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteExperiment != nil {
		s.calls[DeleteExperiment]++
		return s.OnDeleteExperiment(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteExperiment))
}

