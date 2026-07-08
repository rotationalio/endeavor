package api_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/stats"
)

func sampleStats[T stats.Number](samples ...T) stats.Statistics[T] {
	stats := stats.Statistics[T]{}
	stats.Update(samples...)
	return stats
}

func TestUsageConversion(t *testing.T) {
	// Convert a usage store model to an API usage
	model := &models.Usage{
		BaseModel:    tidal.BaseModel{ID: ulid.Make(), Created: fields.Time(time.Now()), Modified: fields.Time(time.Now())},
		Invocations:  sampleStats[int64](100),
		Latency:      sampleStats(100 * time.Millisecond),
		InputTokens:  sampleStats[int64](1000),
		OutputTokens: sampleStats[int64](2000),
		TotalTokens:  sampleStats[int64](3000),
		APICost:      sampleStats[float64](100),
		EnergyCost:   sampleStats[float64](200),
	}

	usage := api.NewUsage(model)
	require.Equal(t, usage.Invocations, model.Invocations)
	require.Equal(t, usage.Latency, model.Latency)
	require.Equal(t, usage.InputTokens, model.InputTokens)
	require.Equal(t, usage.OutputTokens, model.OutputTokens)
	require.Equal(t, usage.TotalTokens, model.TotalTokens)
	require.Equal(t, usage.APICost, model.APICost)
	require.Equal(t, usage.EnergyCost, model.EnergyCost)
}
