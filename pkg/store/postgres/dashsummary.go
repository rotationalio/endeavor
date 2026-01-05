package postgres

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Dashboard Summary Transaction Methods
//===========================================================================

func (t *Tx) ListDashboardSummary() (summary *models.DashboardSummary, err error) {
	//FIXME: return all of the rows
	return summary, nil
}

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int64) (summary *models.MainDashboardSummary, err error) {
	//FIXME: aggregate all and get the newest 'numNewestAgents' as json
	return summary, nil
}

func (t *Tx) RetrieveAgentDashboardSummary(agentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	//FIXME: aggregate by agentID
	return summary, nil
}

func (t *Tx) RetrieveTaskDashboardSummary(taskID ulid.ULID) (summary *models.DashboardSummary, err error) {
	//FIXME: aggregate by taskID
	return summary, nil
}

func (t *Tx) RetrieveExperimentDashboardSummary(experimentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	//FIXME: aggregate by experimentID
	return summary, nil
}

//===========================================================================
// Dashboard Summary Store Methods
//===========================================================================

func (s *Store) ListDashboardSummary(ctx context.Context) (summary *models.DashboardSummary, err error) {
	//FIXME: create txn and wrap its function with this name
	return summary, nil
}

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int64) (summary *models.MainDashboardSummary, err error) {
	//FIXME: create txn and wrap its function with this name
	return summary, nil
}

func (s *Store) RetrieveAgentDashboardSummary(ctx context.Context, agentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	//FIXME: create txn and wrap its function with this name
	return summary, nil
}

func (s *Store) RetrieveTaskDashboardSummary(ctx context.Context, taskID ulid.ULID) (summary *models.DashboardSummary, err error) {
	//FIXME: create txn and wrap its function with this name
	return summary, nil
}

func (s *Store) RetrieveExperimentDashboardSummary(ctx context.Context, experimentID ulid.ULID) (summary *models.DashboardSummary, err error) {
	//FIXME: create txn and wrap its function with this name
	return summary, nil
}

//===========================================================================
// Dashboard Summary Helpers
//===========================================================================

const refreshDashboardSummaryInterval = 15 * time.Second //FIXME: time.Minute

func (t *Tx) refreshDashboardSummaryData(ctx context.Context) {
	// FIXME: refresh mat view conditionally when the timestamp in 'refresh_times' is older than refreshDashboardSummaryInterval
}

// FIXME: call this one after we create/delete agents and tasks and whenever an experiment_run is created or updated or deleted
func (s *Store) refreshDashboardSummaryData(ctx context.Context) {
	// FIXME: wrap the transaction function call with a transaction

}
