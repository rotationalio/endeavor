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
// UsageStore
//===========================================================================

const (
	ListUsages    = "ListUsages"
	CreateUsage   = "CreateUsage"
	RetrieveUsage = "RetrieveUsage"
	UpdateUsage   = "UpdateUsage"
	DeleteUsage   = "DeleteUsage"
)

func (s *Store) ListUsages(filter filter.ListFilter) (tidal.Cursor[*models.Usage], error) {
	if s.OnListUsages != nil {
		s.calls[ListUsages]++
		return s.OnListUsages(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListUsages))
}

func (s *Store) CreateUsage(usage *models.Usage) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateUsage != nil {
		s.calls[CreateUsage]++
		return s.OnCreateUsage(usage)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateUsage))
}

func (s *Store) RetrieveUsage(id ulid.ULID) (*models.Usage, error) {
	if s.OnRetrieveUsage != nil {
		s.calls[RetrieveUsage]++
		return s.OnRetrieveUsage(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveUsage))
}

func (s *Store) UpdateUsage(usage *models.Usage) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateUsage != nil {
		s.calls[UpdateUsage]++
		return s.OnUpdateUsage(usage)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateUsage))
}

func (s *Store) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteUsage != nil {
		s.calls[DeleteUsage]++
		return s.OnDeleteUsage(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteUsage))
}

