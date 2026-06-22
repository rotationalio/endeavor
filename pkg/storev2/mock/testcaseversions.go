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
// TestCaseVersionStore
//===========================================================================

const (
	ListTestCaseVersions    = "ListTestCaseVersions"
	CreateTestCaseVersion   = "CreateTestCaseVersion"
	RetrieveTestCaseVersion = "RetrieveTestCaseVersion"
	UpdateTestCaseVersion   = "UpdateTestCaseVersion"
	DeleteTestCaseVersion   = "DeleteTestCaseVersion"
)

func (s *Store) ListTestCaseVersions(filter filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error) {
	if s.OnListTestCaseVersions != nil {
		s.calls[ListTestCaseVersions]++
		return s.OnListTestCaseVersions(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCaseVersions))
}

func (s *Store) CreateTestCaseVersion(testCaseVersion *models.TestCaseVersion) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTestCaseVersion != nil {
		s.calls[CreateTestCaseVersion]++
		return s.OnCreateTestCaseVersion(testCaseVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTestCaseVersion))
}

func (s *Store) RetrieveTestCaseVersion(id ulid.ULID) (*models.TestCaseVersion, error) {
	if s.OnRetrieveTestCaseVersion != nil {
		s.calls[RetrieveTestCaseVersion]++
		return s.OnRetrieveTestCaseVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTestCaseVersion))
}

func (s *Store) UpdateTestCaseVersion(testCaseVersion *models.TestCaseVersion) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTestCaseVersion != nil {
		s.calls[UpdateTestCaseVersion]++
		return s.OnUpdateTestCaseVersion(testCaseVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTestCaseVersion))
}

func (s *Store) DeleteTestCaseVersion(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTestCaseVersion != nil {
		s.calls[DeleteTestCaseVersion]++
		return s.OnDeleteTestCaseVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTestCaseVersion))
}

