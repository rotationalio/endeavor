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
// LicenseStore
//===========================================================================

const (
	ListLicenses    = "ListLicenses"
	CreateLicense   = "CreateLicense"
	RetrieveLicense = "RetrieveLicense"
	UpdateLicense   = "UpdateLicense"
	DeleteLicense   = "DeleteLicense"
)

func (s *Store) ListLicenses(filter filter.ListFilter) (tidal.Cursor[*models.License], error) {
	if s.OnListLicenses != nil {
		s.calls[ListLicenses]++
		return s.OnListLicenses(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListLicenses))
}

func (s *Store) CreateLicense(license *models.License) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateLicense != nil {
		s.calls[CreateLicense]++
		return s.OnCreateLicense(license)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateLicense))
}

func (s *Store) RetrieveLicense(id ulid.ULID) (*models.License, error) {
	if s.OnRetrieveLicense != nil {
		s.calls[RetrieveLicense]++
		return s.OnRetrieveLicense(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveLicense))
}

func (s *Store) UpdateLicense(license *models.License) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateLicense != nil {
		s.calls[UpdateLicense]++
		return s.OnUpdateLicense(license)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateLicense))
}

func (s *Store) DeleteLicense(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteLicense != nil {
		s.calls[DeleteLicense]++
		return s.OnDeleteLicense(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteLicense))
}

