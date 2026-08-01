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
// ScoreStore
//===========================================================================

const (
	ListScores    = "ListScores"
	CreateScore   = "CreateScore"
	RetrieveScore = "RetrieveScore"
	UpsertScore   = "UpsertScore"
	UpdateScore   = "UpdateScore"
	DeleteScore   = "DeleteScore"
)

func (s *Store) ListScores(filter filter.ListFilter) (tidal.Cursor[*models.Score], error) {
	if s.OnListScores != nil {
		s.calls[ListScores]++
		return s.OnListScores(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListScores))
}

func (s *Store) CreateScore(row *models.Score) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateScore != nil {
		s.calls[CreateScore]++
		return s.OnCreateScore(row)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateScore))
}

func (s *Store) RetrieveScore(reviewerID, generationID, metricID ulid.ULID) (*models.Score, error) {
	if s.OnRetrieveScore != nil {
		s.calls[RetrieveScore]++
		return s.OnRetrieveScore(reviewerID, generationID, metricID)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveScore))
}

func (s *Store) UpsertScore(row *models.Score) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpsertScore != nil {
		s.calls[UpsertScore]++
		return s.OnUpsertScore(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpsertScore))
}

func (s *Store) UpdateScore(row *models.Score) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateScore != nil {
		s.calls[UpdateScore]++
		return s.OnUpdateScore(row)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateScore))
}

func (s *Store) DeleteScore(reviewerID, generationID, metricID ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteScore != nil {
		s.calls[DeleteScore]++
		return s.OnDeleteScore(reviewerID, generationID, metricID)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteScore))
}
