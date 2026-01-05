package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Dashboard Summary Transaction Methods
//===========================================================================

func (t *Tx) ListDashboardSummary() (summary *models.DashboardSummary, err error) {
	return nil, nil
}

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int64) (summary *models.MainDashboardSummary, err error) {
	return nil, nil
}

func (t *Tx) RetrieveAgentDashboardSummary(agentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	return nil, nil
}

func (t *Tx) RetrieveTaskDashboardSummary(taskID ulid.ULID) (summary *models.DashboardSummary, err error) {
	return nil, nil
}

func (t *Tx) RetrieveExperimentDashboardSummary(experimentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	return nil, nil
}

//===========================================================================
// Dashboard Summary Store Methods
//===========================================================================

func (s *Store) ListDashboardSummary(ctx context.Context) (summary *models.DashboardSummary, err error) {
	return nil, nil
}

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int64) (summary *models.MainDashboardSummary, err error) {
	return nil, nil
}

func (s *Store) RetrieveAgentDashboardSummary(ctx context.Context, agentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	return nil, nil
}

func (s *Store) RetrieveTaskDashboardSummary(ctx context.Context, taskID ulid.ULID) (summary *models.DashboardSummary, err error) {
	return nil, nil
}

func (s *Store) RetrieveExperimentDashboardSummary(ctx context.Context, experimentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	return nil, nil
}
