package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// UsageStore
//===========================================================================

const (
	ListUsages     = "ListUsages"
	CreateUsage    = "CreateUsage"
	RetrieveUsage  = "RetrieveUsage"
	UpsertUsage    = "UpsertUsage"
	UpdateUsage    = "UpdateUsage"
	DeleteUsage    = "DeleteUsage"
	AggregateUsage = "AggregateUsage"
	RecordUsage    = "RecordUsage"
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

func (s *Store) UpsertUsage(usage *models.Usage) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnUpsertUsage != nil {
		s.calls[UpsertUsage]++
		return s.OnUpsertUsage(usage)
	}
	panic(errors.Fmt("%s callback is not mocked", UpsertUsage))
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

func (s *Store) AggregateUsage(usage *models.Usage) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnAggregateUsage != nil {
		s.calls[AggregateUsage]++
		return s.OnAggregateUsage(usage)
	}
	panic(errors.Fmt("%s callback is not mocked", AggregateUsage))
}

func (s *Store) RecordUsage(ref resource.Reference, generation *models.Generation) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnRecordUsage != nil {
		s.calls[RecordUsage]++
		return s.OnRecordUsage(ref, generation)
	}
	panic(errors.Fmt("%s callback is not mocked", RecordUsage))
}
