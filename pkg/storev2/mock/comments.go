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
// CommentStore
//===========================================================================

const (
	ListComments    = "ListComments"
	CreateComment   = "CreateComment"
	RetrieveComment = "RetrieveComment"
	UpdateComment   = "UpdateComment"
	DeleteComment   = "DeleteComment"
)

func (s *Store) ListComments(filter filter.ListFilter) (tidal.Cursor[*models.Comment], error) {
	if s.OnListComments != nil {
		s.calls[ListComments]++
		return s.OnListComments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListComments))
}

func (s *Store) CreateComment(comment *models.Comment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateComment != nil {
		s.calls[CreateComment]++
		return s.OnCreateComment(comment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateComment))
}

func (s *Store) RetrieveComment(id ulid.ULID) (*models.Comment, error) {
	if s.OnRetrieveComment != nil {
		s.calls[RetrieveComment]++
		return s.OnRetrieveComment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveComment))
}

func (s *Store) UpdateComment(comment *models.Comment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateComment != nil {
		s.calls[UpdateComment]++
		return s.OnUpdateComment(comment)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateComment))
}

func (s *Store) DeleteComment(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteComment != nil {
		s.calls[DeleteComment]++
		return s.OnDeleteComment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteComment))
}

