package models_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/models/mock"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/stats"
)

// TestUsageCRUDConformance verifies Usage satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestUsageCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Usage]{
		Table:  "usage",
		Create: createConformanceUsage,
		Update: updateConformanceUsage,
		// stats.Statistics has unexported fields, so provide a custom comparator.
		Equal: equalUsage,
		// Scan skipped: tidal's Scan phase compares scanned values with reflect and
		// ignores Equal. stats.Statistics stores samples in unexported fields, so the
		// rebuilt row never matches the original even when Scan itself works.
		// See TestUsage_ScanWithMockScanner.
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDRoundTrip},
	})
}

// TestUsage_ScanWithMockScanner verifies Usage can be scanned; nescessary because
// stats.Statistics implements the sql/driver.Valuer interface on a pointer
// receiver, causing issues with the generic reflect comparison path in tidal,
// unlike many other sql/driver.Valuer implementations.
func TestUsage_ScanWithMockScanner(t *testing.T) {
	want := &Usage{
		BaseModel: mvBase,
	}

	want.Invocations.Update(4, 8, 12)
	want.Latency.Update(50*time.Millisecond, 100*time.Millisecond, 250*time.Millisecond)
	want.InputTokens.Update(128, 256, 512)
	want.OutputTokens.Update(32, 64, 96)
	want.TotalTokens.Update(160, 320, 608)
	want.APICost.Update(0.0125, 0.0250, 0.1250)
	want.EnergyCost.Update(0.0003, 0.0009, 0.0011)

	scanner := mock.NewScanner(
		want.ID.String(),
		mustStatsBlob(t, want.Invocations),
		mustStatsBlob(t, want.Latency),
		mustStatsBlob(t, want.InputTokens),
		mustStatsBlob(t, want.OutputTokens),
		mustStatsBlob(t, want.TotalTokens),
		mustStatsBlob(t, want.APICost),
		mustStatsBlob(t, want.EnergyCost),
		want.Created,
		want.Modified,
	)

	got := &Usage{}
	require.NoError(t, got.Scan(tidal.Retrieve, scanner))
	require.True(t, equalUsage(want, got), "scanned usage should match source row values")
}

//===========================================================================
// CRUD Conformance Helpers
//===========================================================================

func createConformanceUsage() *Usage {
	u := &Usage{}
	u.Invocations.Update(1, 2, 3)
	u.Latency.Update(10*time.Millisecond, 20*time.Millisecond, 30*time.Millisecond)
	u.InputTokens.Update(10, 20, 30)
	u.OutputTokens.Update(5, 10, 15)
	u.TotalTokens.Update(15, 30, 45)
	u.APICost.Update(0.01, 0.02, 0.03)
	u.EnergyCost.Update(0.001, 0.002, 0.003)
	return u
}

func updateConformanceUsage(u *Usage) {
	u.Invocations.Update(4, 8, 12)
	u.Latency.Update(50*time.Millisecond, 100*time.Millisecond, 250*time.Millisecond)
	u.InputTokens.Update(128, 256, 512)
	u.OutputTokens.Update(32, 64, 96)
	u.TotalTokens.Update(160, 320, 608)
	u.APICost.Update(0.0125, 0.0250, 0.1250)
	u.EnergyCost.Update(0.0003, 0.0009, 0.0011)
}

func equalUsage(a, b *Usage) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		equalTime(a.Created, b.Created) &&
		equalTime(a.Modified, b.Modified) &&
		equalStats(a.Invocations, b.Invocations) &&
		equalStats(a.Latency, b.Latency) &&
		equalStats(a.InputTokens, b.InputTokens) &&
		equalStats(a.OutputTokens, b.OutputTokens) &&
		equalStats(a.TotalTokens, b.TotalTokens) &&
		equalStats(a.APICost, b.APICost) &&
		equalStats(a.EnergyCost, b.EnergyCost)
}

// equalTime compares two time.Time values for equality, truncating to the second.
func equalTime(a, b time.Time) bool {
	return a.UTC().Truncate(time.Second).Equal(b.UTC().Truncate(time.Second))
}

// equalStats compares two stats.Statistics values for equality.
func equalStats[T stats.Number](a, b stats.Statistics[T]) bool {
	return a.N() == b.N() &&
		a.Total() == b.Total() &&
		a.Maximum() == b.Maximum() &&
		a.Minimum() == b.Minimum() &&
		almostEqual(a.Mean(), b.Mean()) &&
		almostEqual(a.Variance(), b.Variance()) &&
		almostEqual(a.StdDev(), b.StdDev())
}

// almostEqual compares two float64 values with a small epsilon tolerance.
func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-12
}

// mustStatsBlob converts a stats.Statistics to a []byte by calling Value and
// requiring no error.
func mustStatsBlob[T stats.Number](t *testing.T, s stats.Statistics[T]) []byte {
	t.Helper()

	val, err := s.Value()
	require.NoError(t, err)

	blob, ok := val.([]byte)
	require.True(t, ok)
	return blob
}
