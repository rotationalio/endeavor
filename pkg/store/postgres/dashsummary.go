package postgres

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

//===========================================================================
// Dashboard Summary Transaction Methods
//===========================================================================

const (
	mainDashboardAggregationSQL = "SELECT COALESCE(SUM(api_cost), 0) AS api_cost, COALESCE(SUM(energy_cost), 0) AS energy_cost, COALESCE(SUM(generation_count), 0) AS generation_count, COALESCE(SUM(input_tokens), 0) AS input_tokens, COALESCE(SUM(output_tokens), 0) AS output_tokens, COALESCE(SUM(total_tokens), 0) AS total_tokens, COALESCE(SUM(total_latency), 0) AS total_latency, COALESCE(MIN(min_latency), 0) AS min_latency, COALESCE(MAX(max_latency), 0) AS max_latency, COALESCE(AVG(avg_latency)::INT, 0) AS avg_latency FROM dashboard_summary"
)

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int64) (out *models.MainDashboardSummary, err error) {
	out = &models.MainDashboardSummary{}
	if err = out.Scan(t.QueryRow(mainDashboardAggregationSQL)); err != nil {
		return nil, dbe(err)
	}

	agents := &models.AgentPage{}
	if agents, err = t.ListAgents(&models.ULIDCursor{}); err != nil {
		return nil, err
	}

	out.AgentCount = len(agents.Agents)

	if 0 < numNewestAgents {
		slices.SortFunc(agents.Agents, func(a1, a2 *models.Agent) int { return a1.Created.Compare(a2.Created) })
		out.NewestAgents = agents.Agents[:numNewestAgents]
	}

	return out, nil
}

//===========================================================================
// Dashboard Summary Store Methods
//===========================================================================

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int64) (out *models.MainDashboardSummary, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMainDashboardSummary(numNewestAgents); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

//===========================================================================
// Dashboard Summary Refresh
//===========================================================================

const (
	refreshDashboardSummarySQL = "CALL conditional_refresh_mv('dashboard_summary', '%f SECONDS'::INTERVAL);"
)

func (t *Tx) RefreshDashboardSummary(refreshInterval time.Duration) (err error) {
	if _, err = t.Exec(fmt.Sprintf(refreshDashboardSummarySQL, refreshInterval.Seconds())); err != nil {
		return dbe(err)
	}
	return nil
}

// FIXME: call this one after we create/delete agents and tasks and whenever an experiment_run is created or updated or deleted
func (s *Store) RefreshDashboardSummary(ctx context.Context, refreshInterval time.Duration) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.RefreshDashboardSummary(refreshInterval); err != nil {
		return err
	}

	return tx.Commit()
}
