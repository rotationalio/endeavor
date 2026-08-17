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
// GenerationStore
//===========================================================================

const (
	ListGenerations             = "ListGenerations"
	ListGenerationsForRelease   = "ListGenerationsForRelease"
	CreateGeneration            = "CreateGeneration"
	RetrieveGeneration          = "RetrieveGeneration"
	RetrievePrevNextGenerations = "RetrievePrevNextGenerations"
	UpdateGeneration            = "UpdateGeneration"
	DeleteGeneration            = "DeleteGeneration"
)

func (s *Store) ListGenerations(filter filter.ListFilter) (tidal.Cursor[*models.Generation], error) {
	if s.OnListGenerations != nil {
		s.calls[ListGenerations]++
		return s.OnListGenerations(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListGenerations))
}

func (s *Store) ListGenerationsForRelease(releaseID ulid.ULID, f *filter.Filter) (tidal.Cursor[*models.Generation], error) {
	if s.OnListGenerationsForRelease != nil {
		s.calls[ListGenerationsForRelease]++
		return s.OnListGenerationsForRelease(releaseID, f)
	}
	panic(errors.Fmt("%s callback is not mocked", ListGenerationsForRelease))
}

func (s *Store) CreateGeneration(generation *models.Generation) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateGeneration != nil {
		s.calls[CreateGeneration]++
		return s.OnCreateGeneration(generation)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateGeneration))
}

func (s *Store) RetrieveGeneration(id ulid.ULID) (*models.Generation, error) {
	if s.OnRetrieveGeneration != nil {
		s.calls[RetrieveGeneration]++
		return s.OnRetrieveGeneration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveGeneration))
}

func (s *Store) RetrievePrevNextGenerations(generation *models.Generation) (prev *models.Generation, next *models.Generation, err error) {
	if s.OnRetrievePrevNextGenerations != nil {
		s.calls[RetrievePrevNextGenerations]++
		return s.OnRetrievePrevNextGenerations(generation)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrievePrevNextGenerations))
}

func (s *Store) UpdateGeneration(generation *models.Generation) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateGeneration != nil {
		s.calls[UpdateGeneration]++
		return s.OnUpdateGeneration(generation)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateGeneration))
}

func (s *Store) DeleteGeneration(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteGeneration != nil {
		s.calls[DeleteGeneration]++
		return s.OnDeleteGeneration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteGeneration))
}
