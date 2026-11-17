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
// ModelStore
//===========================================================================

const (
	ModelExistsByName = "ModelExistsByName"
	ListModels        = "ListModels"
	CreateModel       = "CreateModel"
	RetrieveModel     = "RetrieveModel"
	UpdateModel       = "UpdateModel"
	DeleteModel       = "DeleteModel"
)

func (s *Store) ModelExistsByName(name string, providerID *ulid.ULID) (ulid.ULID, error) {
	if s.OnModelExistsByName != nil {
		s.calls[ModelExistsByName]++
		return s.OnModelExistsByName(name, providerID)
	}
	panic(errors.Fmt("%s callback is not mocked", ModelExistsByName))
}

func (s *Store) ListModels(filter filter.ListFilter) (tidal.Cursor[*models.Model], error) {
	if s.OnListModels != nil {
		s.calls[ListModels]++
		return s.OnListModels(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModels))
}

func (s *Store) CreateModel(model *models.Model) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateModel != nil {
		s.calls[CreateModel]++
		return s.OnCreateModel(model)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateModel))
}

func (s *Store) RetrieveModel(id sql.NamedArg) (*models.Model, error) {
	if s.OnRetrieveModel != nil {
		s.calls[RetrieveModel]++
		return s.OnRetrieveModel(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveModel))
}

func (s *Store) UpdateModel(model *models.Model) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateModel != nil {
		s.calls[UpdateModel]++
		return s.OnUpdateModel(model)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateModel))
}

func (s *Store) DeleteModel(id sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteModel != nil {
		s.calls[DeleteModel]++
		return s.OnDeleteModel(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteModel))
}
