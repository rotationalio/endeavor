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
// ReviewStore
//===========================================================================

const (
	ListReviews    = "ListReviews"
	CreateReview   = "CreateReview"
	RetrieveReview = "RetrieveReview"
	UpdateReview   = "UpdateReview"
	DeleteReview   = "DeleteReview"
)

func (s *Store) ListReviews(filter filter.ListFilter) (tidal.Cursor[*models.Review], error) {
	if s.OnListReviews != nil {
		s.calls[ListReviews]++
		return s.OnListReviews(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListReviews))
}

func (s *Store) CreateReview(review *models.Review) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateReview != nil {
		s.calls[CreateReview]++
		return s.OnCreateReview(review)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateReview))
}

func (s *Store) RetrieveReview(id ulid.ULID) (*models.Review, error) {
	if s.OnRetrieveReview != nil {
		s.calls[RetrieveReview]++
		return s.OnRetrieveReview(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveReview))
}

func (s *Store) UpdateReview(review *models.Review) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateReview != nil {
		s.calls[UpdateReview]++
		return s.OnUpdateReview(review)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateReview))
}

func (s *Store) DeleteReview(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteReview != nil {
		s.calls[DeleteReview]++
		return s.OnDeleteReview(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteReview))
}

