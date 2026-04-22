package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

//===========================================================================
// Dashboard summary Transaction methods
//===========================================================================

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int) (summary *models.MainDashboardSummary, err error) {
	mustOn("OnRetrieveMainDashboardSummary", t.OnRetrieveMainDashboardSummary)
	return t.OnRetrieveMainDashboardSummary(numNewestAgents)
}

//===========================================================================
// Dashboard summary Store methods
//===========================================================================

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int) (summary *models.MainDashboardSummary, err error) {
	mustOn("OnRetrieveMainDashboardSummary", s.OnRetrieveMainDashboardSummary)
	return s.OnRetrieveMainDashboardSummary(ctx, numNewestAgents)
}
