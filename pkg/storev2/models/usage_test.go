package models_test

import (
	"testing"
	"time"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/models/mock"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

// TestUsageCRUDConformance verifies Usage satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestUsageCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Usage]{
		Table:  "usage",
		Create: suite.NewUsage,
		Update: suite.UpdateUsage,
		// stats.Statistics has unexported fields, so provide a custom comparator.
		Equal: suite.EqualUsage,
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
		BaseModel: suite.MockBase,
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
		suite.MustStatsBlob(t, want.Invocations),
		suite.MustStatsBlob(t, want.Latency),
		suite.MustStatsBlob(t, want.InputTokens),
		suite.MustStatsBlob(t, want.OutputTokens),
		suite.MustStatsBlob(t, want.TotalTokens),
		suite.MustStatsBlob(t, want.APICost),
		suite.MustStatsBlob(t, want.EnergyCost),
		want.Created,
		want.Modified,
	)

	got := &Usage{}
	require.NoError(t, got.Scan(tidal.Retrieve, scanner))
	require.True(t, suite.EqualUsage(want, got), "scanned usage should match source row values")
}
