package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

//===========================================================================
// MetricStore
//===========================================================================

const (
	ListMetrics              = "ListMetrics"
	ListMetricsForTask       = "ListMetricsForTask"
	ListSystemMetricsForTask = "ListSystemMetricsForTask"
	CreateMetric             = "CreateMetric"
	RetrieveMetric           = "RetrieveMetric"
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

func (s *Store) ListMetricsForTask(taskIDorSlug any, filter *filter.Filter) (tidal.Cursor[*models.Metric], error) {
	if s.OnListMetricsForTask != nil {
		s.calls[ListMetricsForTask]++
		return s.OnListMetricsForTask(taskIDorSlug, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMetricsForTask))
}

func (s *Store) ListSystemMetricsForTask(taskIDorSlug any, filter *filter.Filter) ([]int16, error) {
	if s.OnListSystemMetricsForTask != nil {
		s.calls[ListSystemMetricsForTask]++
		return s.OnListSystemMetricsForTask(taskIDorSlug, filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListSystemMetricsForTask))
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

func (s *Store) RetrieveMetric(id sql.NamedArg) (*models.Metric, error) {
	if s.OnRetrieveMetric != nil {
		s.calls[RetrieveMetric]++
		return s.OnRetrieveMetric(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMetric))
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

func (s *Store) DeleteMetric(id sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMetric != nil {
		s.calls[DeleteMetric]++
		return s.OnDeleteMetric(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMetric))
}
