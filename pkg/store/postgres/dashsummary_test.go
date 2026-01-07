package postgres_test

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func (s *storeTestSuite) TestRetrieveMainDashboardSummary() {
	tx, err := s.store.BeginTx(context.Background(), postgres.WriteOpts)
	s.NoError(err)
	dur := 0 * time.Second
	err = tx.RefreshDashboardSummary(&dur)
	s.NoError(err)
	err = tx.Commit()
	s.NoError(err)

	summary, err := s.store.RetrieveMainDashboardSummary(context.Background(), 5) // test with a number larger than available agents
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
	tx, err := s.store.BeginTx(context.Background(), postgres.WriteOpts)
	s.NoError(err)
	defer tx.Rollback()
	dur := 0 * time.Second

	err = tx.RefreshDashboardSummary(&dur)
	s.NoError(err)

	for range 10 {
		time.Sleep(100 * time.Microsecond)
		err = tx.RefreshDashboardSummary(&dur)
		s.NoError(err)
	}
}
