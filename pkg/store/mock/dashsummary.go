package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

//===========================================================================
// Dashboard summary Transaction methods
//===========================================================================

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int) (summary *models.MainDashboardSummary, err error) {
	t.incCall("RetrieveMainDashboardSummary")
	mustOn("OnRetrieveMainDashboardSummary", t.OnRetrieveMainDashboardSummary)
	return t.OnRetrieveMainDashboardSummary(numNewestAgents)
}

//===========================================================================
// Dashboard summary Store methods
//===========================================================================

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int) (summary *models.MainDashboardSummary, err error) {
	s.incCall("RetrieveMainDashboardSummary")
	fn, _ := s.takeOn("OnRetrieveMainDashboardSummary").(func(ctx context.Context, numNewestAgents int) (*models.MainDashboardSummary, error))
	mustOn("OnRetrieveMainDashboardSummary", fn)
	return fn(ctx, numNewestAgents)
}
