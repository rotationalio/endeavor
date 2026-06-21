package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Metric
//=============================================================================

// TestMetricCRUDConformance verifies Metric satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMetricCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Metric]{
		Table:  "metrics",
		Create: createConformanceMetric,
		Update: updateConformanceMetric,
	})
}

func TestMetric_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		metric := &Metric{
			Name:        "Test Metric",
			Description: "Test Description",
			Type:        enum.MetricTypeBoolean,
		}
		metric.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &metric.BaseModel, tidal.Create)
		require.Equal(t, "Test Description", metric.Description)
		require.Equal(t, "test-metric", metric.Slug)
		require.Equal(t, enum.MetricTypeBoolean, metric.Type)
	})
	t.Run("Update No Slug", func(t *testing.T) {
		metric := &Metric{
			BaseModel: mvBase,
			Name:      "Test Metric",
		}
		metric.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &metric.BaseModel, tidal.Update)
		require.Equal(t, "test-metric", metric.Slug)
	})
	t.Run("Update Slug", func(t *testing.T) {
		metric := &Metric{
			BaseModel: mvBase,
			Slug:      "test-metric-2",
		}
		metric.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &metric.BaseModel, tidal.Update)
		require.Equal(t, "test-metric-2", metric.Slug)
	})
}

func TestMetric_ValidateInvalid(t *testing.T) {
	testCases := []struct {
		metric    *Metric
		operation tidal.Operation
		err       error
	}{
		{
			metric:    &Metric{Name: "", Description: "Test Description", Type: enum.MetricTypeBoolean},
			operation: tidal.Create,
			err:       errors.ErrEmptySlug,
		},
		{
			metric:    &Metric{Name: "Test Metric", Description: "Test Description", Type: enum.MetricTypeUnknown},
			operation: tidal.Create,
			err:       errors.ErrMissingMetricType,
		},
		{
			metric:    &Metric{BaseModel: mvBase, Name: ""},
			operation: tidal.Update,
			err:       errors.ErrEmptySlug,
		},
		{
			metric:    &Metric{BaseModel: mvBase, Name: "Test Metric 2", Slug: "test-metric-2", Description: "Test Description", Type: enum.MetricTypeUnknown},
			operation: tidal.Update,
			err:       errors.ErrMissingMetricType,
		},
	}
	for i, tc := range testCases {
		tc.metric.Prepare(tc.operation)
		err := tc.metric.Validate(tc.operation)
		require.ErrorIs(t, err, tc.err, "should be able to validate metric: test case %d", i)
	}
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceMetric() *Metric {
	return &Metric{
		TaskID:      fxTaskID,
		Name:        "Test Metric",
		Description: "Test Description",
		Type:        enum.MetricTypeBoolean,
		Widget:      enum.WidgetUnknown,
		Options: Options{
			{Label: "up", Value: 1},
			{Label: "down", Value: 0},
		},
		MaxScore: 1,
		MinScore: 0,
		Step:     1,
	}
}

func updateConformanceMetric(m *Metric) {
	m.Name = "Test Metric 2"
	m.Slug = "test-metric-2"
	m.Description = "Test Description 2"
	m.Type = enum.MetricTypeFivePointLikert
	m.Widget = enum.WidgetUnknown
	m.Options = Options{
		{Label: "one", Value: 1},
		{Label: "five", Value: 5},
	}
	m.MaxScore = 5
	m.MinScore = 1
	m.Step = 0.5
}
