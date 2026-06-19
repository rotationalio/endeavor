package models_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestMetricCRUDConformance verifies Metric satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestMetricCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Metric]{
		Table: "metrics",
		Create: func() *Metric {
			suffix := ulid.MakeSecure().String()
			agent := s.insertAgent(fmt.Sprintf("Test Agent %s", suffix), "Test Description")
			task := s.insertTask(agent.ID, fmt.Sprintf("Test Task %s", suffix), "Test Description")
			return &Metric{
				TaskID:      task.ID,
				Name:        "Test Metric",
				Description: "Test Description",
				Type:        enum.MetricTypeBoolean,
			}
		},
		Update: func(m *Metric) {
			m.Name = "Test Metric 2"
			m.Description = "Test Description 2"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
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

func TestMetric_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		testCases := []struct {
			metric    *Metric
			operation tidal.Operation
		}{
			{
				metric:    &Metric{Name: "Test Metric", Description: "Test Description", Type: enum.MetricTypeBoolean},
				operation: tidal.Create,
			},
			{
				metric:    &Metric{Name: "Test Metric", Slug: "test-metric", Description: "Test Description", Type: enum.MetricTypeBoolean},
				operation: tidal.Create,
			},
			{
				metric:    &Metric{BaseModel: mvBase, Name: "Test Metric 2", Description: "Test Description", Type: enum.MetricTypeBoolean},
				operation: tidal.Update,
			},
			{
				metric:    &Metric{BaseModel: mvBase, Name: "Test Metric 2", Slug: "test-metric-2", Description: "Test Description", Type: enum.MetricTypeBoolean},
				operation: tidal.Update,
			},
		}

		for i, tc := range testCases {
			tc.metric.Prepare(tc.operation)
			err := tc.metric.Validate(tc.operation)
			require.NoError(t, err, "should be able to validate metric: test case %d", i)
		}
	})
	t.Run("Invalid", func(t *testing.T) {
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
	})
}
