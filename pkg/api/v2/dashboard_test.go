package api_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/stats"
)

//=============================================================================
// Dashboard API Model Conversions
//=============================================================================

func TestOperationsMetricsModelRoundTrip(t *testing.T) {
	store := &models.OperationMetrics{
		AgentCount:      sql.NullInt64{Int64: 1, Valid: true},
		TeamMemberCount: sql.NullInt64{Int64: 2, Valid: true},
		GenerationCount: sql.NullInt64{Int64: 3, Valid: true},
		APICost:         stats.Statistics[float64]{},
	}
	out := api.NewOperationsMetrics(store)
	require.Equal(t, store.AgentCount.Int64, *out.AgentCount)
	require.Equal(t, store.TeamMemberCount.Int64, *out.TeamMemberCount)
	require.Equal(t, store.GenerationCount.Int64, *out.GenerationCount)
	require.Equal(t, store.APICost.Total(), out.APICost)
}

func TestUsageMetricsModelRoundTrip(t *testing.T) {
	store := &models.Usage{
		EnergyCost:   stats.Statistics[float64]{},
		InputTokens:  stats.Statistics[int64]{},
		OutputTokens: stats.Statistics[int64]{},
		TotalTokens:  stats.Statistics[int64]{},
	}
	out := api.NewUsageInfo(store)
	require.Equal(t, store.EnergyCost.Total(), out.EnergyCost)
	require.Equal(t, store.InputTokens.Total(), out.InputTokens)
	require.Equal(t, store.OutputTokens.Total(), out.OutputTokens)
	require.Equal(t, store.TotalTokens.Total(), out.TotalTokens)
}

func TestPerformanceMetricsModelRoundTrip(t *testing.T) {
	store := &models.Usage{
		Latency: stats.Statistics[time.Duration]{},
	}
	out := api.NewPerformanceMetrics(store)
	require.Equal(t, store.Latency.Mean(), out.AvgLatency)
	require.Equal(t, store.Latency.Minimum(), out.MinLatency)
	require.Equal(t, store.Latency.Maximum(), out.MaxLatency)
	require.Equal(t, store.Latency.Total(), out.TotalLatency)
}

func TestValidateUsageQuery(t *testing.T) {
	t.Run("default request valid", func(t *testing.T) {
		req := &api.UsageQuery{}
		require.NoError(t, req.Validate())
	})

	t.Run("start must be before end", func(t *testing.T) {
		req := &api.UsageQuery{
			Start: time.Now().AddDate(0, 0, 1),
			End:   time.Now(),
		}
		require.Error(t, req.Validate())
	})
}

func TestValidateUsagePreset(t *testing.T) {
	for _, tt := range []struct {
		period string
		days   int
	}{
		{"7", 7},
		{"30", 30},
		{"90", 90},
		{"ytd", 0},
	} {
		t.Run(tt.period, func(t *testing.T) {
			query := &api.UsageQuery{Period: tt.period}
			before := time.Now().UTC().Truncate(24 * time.Hour)
			require.NoError(t, query.Validate())
			after := time.Now().UTC().Truncate(24 * time.Hour)
			endDay := query.End.Truncate(24 * time.Hour)
			require.Contains(t, []time.Time{before, after}, endDay)
			require.Equal(t, endDay.AddDate(0, 0, 1).Add(-time.Nanosecond), query.End)
			if tt.period == "ytd" {
				require.Equal(t, time.Date(endDay.Year(), time.January, 1, 0, 0, 0, 0, time.UTC), query.Start)
			} else {
				require.Equal(t, endDay.AddDate(0, 0, 1-tt.days), query.Start)
			}
		})
	}

	for _, query := range []*api.UsageQuery{
		{Period: "custom"},
		{Period: "week"},
		{Period: "7", Start: time.Now()},
		{Period: "7", End: time.Now()},
	} {
		require.Error(t, query.Validate())
	}
}

func TestValidateUsageMetricQuery(t *testing.T) {
	t.Run("metric must be specified", func(t *testing.T) {
		req := &api.UsageMetricQuery{}
		require.Error(t, req.Validate())
	})

	t.Run("start must be before end", func(t *testing.T) {
		req := &api.UsageMetricQuery{
			UsageQuery: api.UsageQuery{
				Start: time.Now().AddDate(0, 0, 1),
				End:   time.Now(),
			},
		}
		require.Error(t, req.Validate())
	})
}
