package postgres_test

import (
	"context"
	"time"
)

func (s *storeTestSuite) TestRetrieveMainDashboardSummary() {
	ctx := context.Background()
	err := s.store.RefreshDashboardSummary(ctx, 0*time.Second)
	s.NoError(err)

	summary, err := s.store.RetrieveMainDashboardSummary(ctx, 1)
	s.NoError(err)
	s.NotNil(summary)
	s.Equal(1, summary.AgentCount)
	s.Len(summary.NewestAgents, 1)
	s.Equal(float64(34), summary.APICost)
	s.Equal(float64(37), summary.EnergyCost)
	s.Equal(int64(3), summary.GenerationCount)
	s.Equal(int64(42), summary.InputTokens)
	s.Equal(int64(30), summary.OutputTokens)
	s.Equal(int64(72), summary.TotalTokens)
	s.Equal(time.Duration(33), summary.TotalLatency())
	s.Equal(time.Duration(10), summary.MinLatency())
	s.Equal(time.Duration(12), summary.MaxLatency())
	s.Equal(time.Duration(11), summary.AvgLatency())
}

func (s *storeTestSuite) TestRefreshDashboardSummary() {
	ctx := context.Background()

	err := s.store.RefreshDashboardSummary(ctx, 0*time.Second)
	s.NoError(err)

	time.Sleep(1 * time.Second)

	err = s.store.RefreshDashboardSummary(ctx, 0*time.Second)
	s.NoError(err)
}
