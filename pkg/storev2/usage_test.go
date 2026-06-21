package store_test

import (
	"math"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/x/stats"
)

//=============================================================================
// Usage
//=============================================================================

// TestUsageCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestUsageCRUDRoundTrip() {
	ctx := s.Context()

	usage := newStoreUsage()
	require.NoError(s.T(), s.Store.CreateUsage(ctx, usage))
	require.False(s.T(), usage.ID.IsZero())

	rows, err := s.Store.ListUsages(ctx, (&filter.Filter{}).Where("id", filter.Eq, usage.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), equalUsage(usage, rows[0]))

	retrieved, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), equalUsage(usage, retrieved))

	updateStoreUsage(retrieved)
	require.NoError(s.T(), s.Store.UpdateUsage(ctx, retrieved))

	updated, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), equalUsage(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteUsage(ctx, usage.ID))

	_, err = s.Store.RetrieveUsage(ctx, usage.ID)
	require.Error(s.T(), err)
}

//===========================================================================
// Helpers
//===========================================================================

// newStoreUsage returns a usage row with deterministic aggregate statistics.
func newStoreUsage() *models.Usage {
	u := &models.Usage{}
	u.Invocations.Update(1, 2, 3)
	u.Latency.Update(10*time.Millisecond, 20*time.Millisecond, 30*time.Millisecond)
	u.InputTokens.Update(10, 20, 30)
	u.OutputTokens.Update(5, 10, 15)
	u.TotalTokens.Update(15, 30, 45)
	u.APICost.Update(0.01, 0.02, 0.03)
	u.EnergyCost.Update(0.001, 0.002, 0.003)
	return u
}

// updateStoreUsage mutates aggregate statistics for update roundtrip tests.
func updateStoreUsage(u *models.Usage) {
	u.Invocations.Update(4, 8, 12)
	u.Latency.Update(50*time.Millisecond, 100*time.Millisecond, 250*time.Millisecond)
	u.InputTokens.Update(128, 256, 512)
	u.OutputTokens.Update(32, 64, 96)
	u.TotalTokens.Update(160, 320, 608)
	u.APICost.Update(0.0125, 0.0250, 0.1250)
	u.EnergyCost.Update(0.0003, 0.0009, 0.0011)
}

// equalUsage compares two usage rows, including serialized statistics fields.
func equalUsage(a, b *models.Usage) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		equalUsageTime(a.Created, b.Created) &&
		equalUsageTime(a.Modified, b.Modified) &&
		equalUsageStats(a.Invocations, b.Invocations) &&
		equalUsageStats(a.Latency, b.Latency) &&
		equalUsageStats(a.InputTokens, b.InputTokens) &&
		equalUsageStats(a.OutputTokens, b.OutputTokens) &&
		equalUsageStats(a.TotalTokens, b.TotalTokens) &&
		equalUsageStats(a.APICost, b.APICost) &&
		equalUsageStats(a.EnergyCost, b.EnergyCost)
}

// equalUsageTime compares two time.Time values truncated to the second.
func equalUsageTime(a, b time.Time) bool {
	return a.UTC().Truncate(time.Second).Equal(b.UTC().Truncate(time.Second))
}

// equalUsageStats compares two stats.Statistics values for equality.
func equalUsageStats[T stats.Number](a, b stats.Statistics[T]) bool {
	return a.N() == b.N() &&
		a.Total() == b.Total() &&
		a.Maximum() == b.Maximum() &&
		a.Minimum() == b.Minimum() &&
		almostEqualUsage(a.Mean(), b.Mean()) &&
		almostEqualUsage(a.Variance(), b.Variance()) &&
		almostEqualUsage(a.StdDev(), b.StdDev())
}

// almostEqualUsage compares two float64 values with a small epsilon tolerance.
func almostEqualUsage(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}
