package suite

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/x/stats"
)

// NewUsage returns a usage row with deterministic aggregate statistics.
func NewUsage() *models.Usage {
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

// UpdateUsage mutates aggregate statistics for update roundtrip tests.
func UpdateUsage(u *models.Usage) {
	u.Invocations.Update(4, 8, 12)
	u.Latency.Update(50*time.Millisecond, 100*time.Millisecond, 250*time.Millisecond)
	u.InputTokens.Update(128, 256, 512)
	u.OutputTokens.Update(32, 64, 96)
	u.TotalTokens.Update(160, 320, 608)
	u.APICost.Update(0.0125, 0.0250, 0.1250)
	u.EnergyCost.Update(0.0003, 0.0009, 0.0011)
}

// EqualUsage compares two usage rows, including serialized statistics fields.
func EqualUsage(a, b *models.Usage) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified) &&
		EqualStats(a.Invocations, b.Invocations) &&
		EqualStats(a.Latency, b.Latency) &&
		EqualStats(a.InputTokens, b.InputTokens) &&
		EqualStats(a.OutputTokens, b.OutputTokens) &&
		EqualStats(a.TotalTokens, b.TotalTokens) &&
		EqualStats(a.APICost, b.APICost) &&
		EqualStats(a.EnergyCost, b.EnergyCost)
}

// MustStatsBlob converts stats.Statistics to []byte for mock scanner tests.
func MustStatsBlob[T stats.Number](tb testing.TB, s stats.Statistics[T]) []byte {
	tb.Helper()

	val, err := s.Value()
	require.NoError(tb, err)

	blob, ok := val.([]byte)
	require.True(tb, ok)
	return blob
}
