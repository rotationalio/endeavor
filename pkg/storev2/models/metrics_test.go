package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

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
		Create: suite.NewMetric,
		Update: suite.UpdateMetric,
	})
}

func TestMetric_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		metric := &Metric{
			Name:        "Test Metric",
			Description: sql.NullString{String: "Test Description", Valid: true},
			Type:        enum.MetricTypeBoolean,
		}
		metric.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &metric.BaseModel, tidal.Create)
		require.Equal(t, sql.NullString{String: "Test Description", Valid: true}, metric.Description)
		require.Equal(t, "test-metric", metric.Slug)
		require.Equal(t, enum.MetricTypeBoolean, metric.Type)
	})
	t.Run("Update No Slug", func(t *testing.T) {
		metric := &Metric{
			BaseModel: suite.MockBase,
			Name:      "Test Metric",
		}
		metric.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &metric.BaseModel, tidal.Update)
		require.Equal(t, "test-metric", metric.Slug)
	})
	t.Run("Update Slug", func(t *testing.T) {
		metric := &Metric{
			BaseModel: suite.MockBase,
			Slug:      "test-metric-2",
		}
		metric.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &metric.BaseModel, tidal.Update)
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
			metric:    &Metric{Name: "", Description: sql.NullString{String: "Test Description", Valid: true}, Type: enum.MetricTypeBoolean},
			operation: tidal.Create,
			err:       errors.ErrEmptySlug,
		},
		{
			metric:    &Metric{Name: "Test Metric", Description: sql.NullString{String: "Test Description", Valid: true}, Type: enum.MetricTypeUnknown},
			operation: tidal.Create,
			err:       errors.ErrMissingMetricType,
		},
		{
			metric:    &Metric{BaseModel: suite.MockBase, Name: ""},
			operation: tidal.Update,
			err:       errors.ErrEmptySlug,
		},
		{
			metric:    &Metric{BaseModel: suite.MockBase, Name: "Test Metric 2", Slug: "test-metric-2", Description: sql.NullString{String: "Test Description", Valid: true}, Type: enum.MetricTypeUnknown},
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
