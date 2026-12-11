package api_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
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
			Metric: enum.UsageMetricAPICost,
		}
		require.Error(t, req.Validate())
	})

	t.Run("7 day period resolves to full UTC days", func(t *testing.T) {
		req := &api.UsageMetricQuery{
			UsageQuery: api.UsageQuery{Period: api.UsagePeriod7},
			Metric:     enum.UsageMetricAPICost,
		}
		require.NoError(t, req.Validate())
		require.Equal(t, time.UTC, req.Start.Location())
		require.Equal(t, time.UTC, req.End.Location())
		require.Equal(t, req.Start.Truncate(24*time.Hour), req.Start)
		require.Equal(t, req.Start.AddDate(0, 0, 7).Add(-time.Nanosecond), req.End)
	})
}
