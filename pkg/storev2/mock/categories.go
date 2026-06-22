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
// CategoryStore
//===========================================================================

const (
	ListCategories   = "ListCategories"
	CreateCategory   = "CreateCategory"
	RetrieveCategory = "RetrieveCategory"
	UpdateCategory   = "UpdateCategory"
	DeleteCategory   = "DeleteCategory"
)

func (s *Store) ListCategories(filter filter.ListFilter) (tidal.Cursor[*models.Category], error) {
	if s.OnListCategories != nil {
		s.calls[ListCategories]++
		return s.OnListCategories(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListCategories))
}

func (s *Store) CreateCategory(category *models.Category) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateCategory != nil {
		s.calls[CreateCategory]++
		return s.OnCreateCategory(category)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateCategory))
}

func (s *Store) RetrieveCategory(id ulid.ULID) (*models.Category, error) {
	if s.OnRetrieveCategory != nil {
		s.calls[RetrieveCategory]++
		return s.OnRetrieveCategory(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveCategory))
}

func (s *Store) UpdateCategory(category *models.Category) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateCategory != nil {
		s.calls[UpdateCategory]++
		return s.OnUpdateCategory(category)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateCategory))
}

func (s *Store) DeleteCategory(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteCategory != nil {
		s.calls[DeleteCategory]++
		return s.OnDeleteCategory(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteCategory))
}

