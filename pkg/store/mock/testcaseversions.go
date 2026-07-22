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
// TestCaseVersionStore
//===========================================================================

const (
	ListTestCaseVersions          = "ListTestCaseVersions"
	CreateTestCaseVersion         = "CreateTestCaseVersion"
	RetrieveLatestTestCaseVersion = "RetrieveLatestTestCaseVersion"
	RetrieveVersionForTestCase    = "RetrieveVersionForTestCase"
	RetrieveTestCaseVersion       = "RetrieveTestCaseVersion"
	UpdateTestCaseVersion         = "UpdateTestCaseVersion"
	DeleteTestCaseVersion         = "DeleteTestCaseVersion"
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

func (s *Store) RetrieveLatestTestCaseVersion(testcaseID ulid.ULID) (*models.TestCaseVersion, error) {
	if s.OnRetrieveLatestTestCaseVersion != nil {
		s.calls[RetrieveLatestTestCaseVersion]++
		return s.OnRetrieveLatestTestCaseVersion(testcaseID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveLatestTestCaseVersion))
}

func (s *Store) RetrieveVersionForTestCase(testcaseID ulid.ULID, version int) (*models.TestCaseVersion, error) {
	if s.OnRetrieveVersionForTestCase != nil {
		s.calls[RetrieveVersionForTestCase]++
		return s.OnRetrieveVersionForTestCase(testcaseID, version)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveVersionForTestCase))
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
