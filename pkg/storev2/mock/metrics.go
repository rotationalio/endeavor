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
// MetricStore
//===========================================================================

const (
	ListMetrics              = "ListMetrics"
	CreateMetric             = "CreateMetric"
	RetrieveMetric           = "RetrieveMetric"
	RetrieveMetricByTaskSlug = "RetrieveMetricByTaskSlug"
	UpdateMetric             = "UpdateMetric"
	DeleteMetric             = "DeleteMetric"
)

func (s *Store) ListMetrics(filter filter.ListFilter) (tidal.Cursor[*models.Metric], error) {
	if s.OnListMetrics != nil {
		s.calls[ListMetrics]++
		return s.OnListMetrics(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMetrics))
}

func (s *Store) CreateMetric(metric *models.Metric) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMetric != nil {
		s.calls[CreateMetric]++
		return s.OnCreateMetric(metric)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMetric))
}

func (s *Store) RetrieveMetric(id ulid.ULID) (*models.Metric, error) {
	if s.OnRetrieveMetric != nil {
		s.calls[RetrieveMetric]++
		return s.OnRetrieveMetric(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMetric))
}

func (s *Store) RetrieveMetricByTaskSlug(taskID ulid.ULID, slug string) (*models.Metric, error) {
	if s.OnRetrieveMetricByTaskSlug != nil {
		s.calls[RetrieveMetricByTaskSlug]++
		return s.OnRetrieveMetricByTaskSlug(taskID, slug)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMetricByTaskSlug))
}

func (s *Store) UpdateMetric(metric *models.Metric) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMetric != nil {
		s.calls[UpdateMetric]++
		return s.OnUpdateMetric(metric)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMetric))
}

func (s *Store) DeleteMetric(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMetric != nil {
		s.calls[DeleteMetric]++
		return s.OnDeleteMetric(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMetric))
}

