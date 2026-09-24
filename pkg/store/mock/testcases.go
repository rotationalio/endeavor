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
// TestCaseStore
//===========================================================================

const (
	ListTestCases            = "ListTestCases"
	CreateTestCase           = "CreateTestCase"
	RetrieveTestCase         = "RetrieveTestCase"
	UpdateTestCase           = "UpdateTestCase"
	DeleteTestCase           = "DeleteTestCase"
	CreateCompassTestCase    = "CreateCompassTestCase"
	PopulateTestCaseVersions = "PopulateTestCaseVersions"
)

func (s *Store) ListTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if s.OnListTestCases != nil {
		s.calls[ListTestCases]++
		return s.OnListTestCases(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCases))
}

func (s *Store) CreateTestCase(testCase *models.TestCase) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTestCase != nil {
		s.calls[CreateTestCase]++
		return s.OnCreateTestCase(testCase)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTestCase))
}

func (s *Store) RetrieveTestCase(id ulid.ULID) (*models.TestCase, error) {
	if s.OnRetrieveTestCase != nil {
		s.calls[RetrieveTestCase]++
		return s.OnRetrieveTestCase(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTestCase))
}

func (s *Store) UpdateTestCase(testCase *models.TestCase) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTestCase != nil {
		s.calls[UpdateTestCase]++
		return s.OnUpdateTestCase(testCase)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTestCase))
}

func (s *Store) DeleteTestCase(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTestCase != nil {
		s.calls[DeleteTestCase]++
		return s.OnDeleteTestCase(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTestCase))
}

func (s *Store) CreateCompassTestCase(taskID ulid.ULID, testCase *models.TestCase, testCaseVersion *models.TestCaseVersion) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnCreateCompassTestCase != nil {
		s.calls[CreateCompassTestCase]++
		return s.OnCreateCompassTestCase(taskID, testCase, testCaseVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateCompassTestCase))
}

func (s *Store) PopulateTestCaseVersions(testCases []*models.TestCase) error {
	if s.OnPopulateTestCaseVersions != nil {
		s.calls[PopulateTestCaseVersions]++
		return s.OnPopulateTestCaseVersions(testCases)
	}
	panic(errors.Fmt("%s callback is not mocked", PopulateTestCaseVersions))
}
