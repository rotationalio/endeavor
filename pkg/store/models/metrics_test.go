package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/ulid"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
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
		Create: func() *Metric { return suite.NewMetric(ulid.Null) },
		Update: suite.UpdateMetric,
		Equal: func(a, b *Metric) bool {
			return a.Equal(b)
		},
	})
}

func TestMetric_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		metric := &Metric{
			Name:        "Test Metric",
			Description: sql.NullString{String: "Test Description", Valid: true},
			Scoring:     scoring.Boolean,
		}
		metric.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &metric.BaseModel, tidal.Create)
		require.Equal(t, sql.NullString{String: "Test Description", Valid: true}, metric.Description)
		require.Equal(t, "test-metric", metric.Slug)
		require.Equal(t, scoring.Boolean, metric.Scoring)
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
			metric:    &Metric{Name: "", Description: sql.NullString{String: "Test Description", Valid: true}, Scoring: scoring.Boolean},
			operation: tidal.Create,
			err:       errors.ErrEmptySlug,
		},
		{
			metric:    &Metric{Name: "Test Metric", Description: sql.NullString{String: "Test Description", Valid: true}, Scoring: scoring.Unknown},
			operation: tidal.Create,
			err:       errors.ErrMissingMetricScoring,
		},
		{
			metric:    &Metric{BaseModel: suite.MockBase, Name: ""},
			operation: tidal.Update,
			err:       errors.ErrEmptySlug,
		},
		{
			metric:    &Metric{BaseModel: suite.MockBase, Name: "Test Metric 2", Slug: "test-metric-2", Description: sql.NullString{String: "Test Description", Valid: true}, Scoring: scoring.Unknown},
			operation: tidal.Update,
			err:       errors.ErrMissingMetricScoring,
		},
	}
	for i, tc := range testCases {
		tc.metric.Prepare(tc.operation)
		err := tc.metric.Validate(tc.operation)
		require.ErrorIs(t, err, tc.err, "should be able to validate metric: test case %d", i)
	}
}

func TestMetric_ValidateUpdateWithoutTask(t *testing.T) {
	metric := &Metric{
		BaseModel: suite.MockBase,
		Name:      "Test Metric",
		Slug:      "test-metric",
		Scoring:   scoring.Boolean,
	}

	metric.Prepare(tidal.Update)
	require.NotErrorIs(t, metric.Validate(tidal.Update), errors.ErrMissingTaskIdentifier)
}
