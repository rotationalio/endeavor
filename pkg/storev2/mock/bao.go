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
// BAOStore
//===========================================================================

const (
	ListBAOs    = "ListBAOs"
	CreateBAO   = "CreateBAO"
	RetrieveBAO = "RetrieveBAO"
	UpdateBAO   = "UpdateBAO"
	DeleteBAO   = "DeleteBAO"
)

func (s *Store) ListBAOs(filter filter.ListFilter) (tidal.Cursor[*models.BAO], error) {
	if s.OnListBAOs != nil {
		s.calls[ListBAOs]++
		return s.OnListBAOs(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListBAOs))
}

func (s *Store) CreateBAO(bao *models.BAO) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateBAO != nil {
		s.calls[CreateBAO]++
		return s.OnCreateBAO(bao)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateBAO))
}

func (s *Store) RetrieveBAO(id ulid.ULID) (*models.BAO, error) {
	if s.OnRetrieveBAO != nil {
		s.calls[RetrieveBAO]++
		return s.OnRetrieveBAO(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveBAO))
}

func (s *Store) UpdateBAO(bao *models.BAO) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateBAO != nil {
		s.calls[UpdateBAO]++
		return s.OnUpdateBAO(bao)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateBAO))
}

func (s *Store) DeleteBAO(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteBAO != nil {
		s.calls[DeleteBAO]++
		return s.OnDeleteBAO(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteBAO))
}

