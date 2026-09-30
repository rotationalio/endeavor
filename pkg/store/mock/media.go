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
// MediaStore
//===========================================================================

const (
	ListMedia            = "ListMedia"
	CreateMedia          = "CreateMedia"
	RetrieveMedia        = "RetrieveMedia"
	RetrieveMediaByURI   = "RetrieveMediaByURI"
	CountMediaByChecksum = "CountMediaByChecksum"
	UpdateMedia          = "UpdateMedia"
	DeleteMedia          = "DeleteMedia"
	SearchMedia          = "SearchMedia"
)

func (s *Store) ListMedia(filter filter.ListFilter) (tidal.Cursor[*models.Media], error) {
	if s.OnListMedia != nil {
		s.calls[ListMedia]++
		return s.OnListMedia(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMedia))
}

func (s *Store) CreateMedia(m *models.Media) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMedia != nil {
		s.calls[CreateMedia]++
		return s.OnCreateMedia(m)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMedia))
}

func (s *Store) RetrieveMedia(id ulid.ULID) (*models.Media, error) {
	if s.OnRetrieveMedia != nil {
		s.calls[RetrieveMedia]++
		return s.OnRetrieveMedia(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMedia))
}

func (s *Store) RetrieveMediaByURI(uri string) (*models.Media, error) {
	if s.OnRetrieveMediaByURI != nil {
		s.calls[RetrieveMediaByURI]++
		return s.OnRetrieveMediaByURI(uri)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMediaByURI))
}

func (s *Store) CountMediaByChecksum(checksum []byte) (int64, error) {
	if s.OnCountMediaByChecksum != nil {
		s.calls[CountMediaByChecksum]++
		return s.OnCountMediaByChecksum(checksum)
	}
	panic(errors.Fmt("%s callback is not mocked", CountMediaByChecksum))
}

func (s *Store) UpdateMedia(m *models.Media) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMedia != nil {
		s.calls[UpdateMedia]++
		return s.OnUpdateMedia(m)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMedia))
}

func (s *Store) DeleteMedia(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMedia != nil {
		s.calls[DeleteMedia]++
		return s.OnDeleteMedia(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMedia))
}

func (s *Store) SearchMedia(query string, filter filter.ListFilter) (tidal.Cursor[*models.Media], error) {
	if s.OnSearchMedia != nil {
		s.calls[SearchMedia]++
		return s.OnSearchMedia(query, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", SearchMedia))
}
