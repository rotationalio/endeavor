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
// SchemaStore
//===========================================================================

const (
	ListSchemas    = "ListSchemas"
	CreateSchema   = "CreateSchema"
	RetrieveSchema = "RetrieveSchema"
	UpdateSchema   = "UpdateSchema"
	DeleteSchema   = "DeleteSchema"
)

func (s *Store) ListSchemas(filter filter.ListFilter) (tidal.Cursor[*models.Schema], error) {
	if s.OnListSchemas != nil {
		s.calls[ListSchemas]++
		return s.OnListSchemas(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListSchemas))
}

func (s *Store) CreateSchema(schema *models.Schema) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateSchema != nil {
		s.calls[CreateSchema]++
		return s.OnCreateSchema(schema)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateSchema))
}

func (s *Store) RetrieveSchema(id ulid.ULID) (*models.Schema, error) {
	if s.OnRetrieveSchema != nil {
		s.calls[RetrieveSchema]++
		return s.OnRetrieveSchema(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveSchema))
}

func (s *Store) UpdateSchema(schema *models.Schema) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateSchema != nil {
		s.calls[UpdateSchema]++
		return s.OnUpdateSchema(schema)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateSchema))
}

func (s *Store) DeleteSchema(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteSchema != nil {
		s.calls[DeleteSchema]++
		return s.OnDeleteSchema(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteSchema))
}

