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
// ExperimentStore
//===========================================================================

const (
	ListExperiments            = "ListExperiments"
	CreateExperiment           = "CreateExperiment"
	ExperimentExists           = "ExperimentExists"
	RetrieveExperiment         = "RetrieveExperiment"
	UpdateExperiment           = "UpdateExperiment"
	DeleteExperiment           = "DeleteExperiment"
	CreateExperiments          = "CreateExperiments"
	UpdateExperimentStatus     = "UpdateExperimentStatus"
	ExperimentReady            = "ExperimentReady"
	LoadExperimentCapabilities = "LoadExperimentCapabilities"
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

func (s *Store) CreateExperiments(experiments []*models.Experiment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnCreateExperiments != nil {
		s.calls[CreateExperiments]++
		return s.OnCreateExperiments(experiments)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperiments))
}

func (s *Store) UpdateExperimentStatus(experimentID ulid.ULID) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateExperimentStatus != nil {
		s.calls[UpdateExperimentStatus]++
		return s.OnUpdateExperimentStatus(experimentID)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateExperimentStatus))
}

func (s *Store) ExperimentReady(experimentID ulid.ULID) error {
	if s.OnExperimentReady != nil {
		s.calls[ExperimentReady]++
		return s.OnExperimentReady(experimentID)
	}
	panic(errors.Fmt("%s callback is not mocked", ExperimentReady))
}

func (s *Store) LoadExperimentCapabilities(experiment *models.Experiment) error {
	if s.OnLoadExperimentCapabilities != nil {
		s.calls[LoadExperimentCapabilities]++
		return s.OnLoadExperimentCapabilities(experiment)
	}
	panic(errors.Fmt("%s callback is not mocked", LoadExperimentCapabilities))
}

//===========================================================================
// ExperimentTestCaseStore
//===========================================================================

const (
	ListTestCasesForExperiment = "ListTestCasesForExperiment"
	ListExperimentTestCases    = "ListExperimentTestCases"
	CreateExperimentTestCase   = "CreateExperimentTestCase"
	RetrieveExperimentTestCase = "RetrieveExperimentTestCase"
	UpdateExperimentTestCase   = "UpdateExperimentTestCase"
	DeleteExperimentTestCase   = "DeleteExperimentTestCase"
)

func (s *Store) ListTestCasesForExperiment(idOrSlug sql.NamedArg, filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if s.OnListTestCasesForExperiment != nil {
		s.calls[ListTestCasesForExperiment]++
		return s.OnListTestCasesForExperiment(idOrSlug, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCasesForExperiment))
}

func (s *Store) ListExperimentTestCases(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
	if s.OnListExperimentTestCases != nil {
		s.calls[ListExperimentTestCases]++
		return s.OnListExperimentTestCases(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListExperimentTestCases))
}

func (s *Store) CreateExperimentTestCase(row *models.ExperimentTestCase) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateExperimentTestCase != nil {
		s.calls[CreateExperimentTestCase]++
		return s.OnCreateExperimentTestCase(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperimentTestCase))
}

func (s *Store) RetrieveExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (*models.ExperimentTestCase, error) {
	if s.OnRetrieveExperimentTestCase != nil {
		s.calls[RetrieveExperimentTestCase]++
		return s.OnRetrieveExperimentTestCase(experimentID, testCaseVersionID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveExperimentTestCase))
}

func (s *Store) UpdateExperimentTestCase(row *models.ExperimentTestCase) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateExperimentTestCase != nil {
		s.calls[UpdateExperimentTestCase]++
		return s.OnUpdateExperimentTestCase(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateExperimentTestCase))
}

func (s *Store) DeleteExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteExperimentTestCase != nil {
		s.calls[DeleteExperimentTestCase]++
		return s.OnDeleteExperimentTestCase(experimentID, testCaseVersionID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteExperimentTestCase))
}
