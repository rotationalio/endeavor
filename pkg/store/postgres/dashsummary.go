package postgres

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

//===========================================================================
// Dashboard Summary Transaction Methods
//===========================================================================

const (
	mainDashboardAggregationSQL = "SELECT COALESCE(SUM(api_cost), 0) AS api_cost, COALESCE(SUM(energy_cost), 0) AS energy_cost, COALESCE(SUM(generation_count), 0) AS generation_count, COALESCE(SUM(input_tokens), 0) AS input_tokens, COALESCE(SUM(output_tokens), 0) AS output_tokens, COALESCE(SUM(total_tokens), 0) AS total_tokens, COALESCE(SUM(total_latency), 0) AS total_latency, COALESCE(MIN(min_latency), 0) AS min_latency, COALESCE(MAX(max_latency), 0) AS max_latency, COALESCE((SUM(total_latency)/SUM(generation_count))::BIGINT, 0) AS avg_latency FROM dashboard_summary"
)

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int) (out *models.MainDashboardSummary, err error) {
	_, spanClose := t.Span("retrieveMainDashboardSummary")
	defer func() { spanClose(err) }()

	// Ensure that the summary is sometimes refreshed when it is retrieved. This
	// is important because some generations would otherwise not be counted
	// because they were generated within the refresh interval of a previous
	// refresh and this refresh function is only called here and when certain
	// store events occur.
	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		log.Debug().Err(err).Str("operation", "RetrieveMainDashboardSummary").Msg("could not refresh dashboard summary")
	}

	out = &models.MainDashboardSummary{}
	if err = out.Scan(t.QueryRow(mainDashboardAggregationSQL)); err != nil {
		return nil, dbe(err)
	}

	agents := &models.AgentPage{}
	if agents, err = t.ListAgents(&models.ULIDCursor{}); err != nil {
		return nil, err
	}

	out.AgentCount = int64(len(agents.Agents))

	if 0 < numNewestAgents {
		if len(agents.Agents) < numNewestAgents {
			numNewestAgents = len(agents.Agents)
		}
		// Sort by newest first
		slices.SortFunc(agents.Agents, func(a1, a2 *models.Agent) int { return a2.Created.Compare(a1.Created) })
		out.NewestAgents = agents.Agents[:numNewestAgents]
	}

	users := &models.UserPage{}
	if users, err = t.ListUsers(&models.ULIDCursor{}); err != nil {
		return nil, err
	}

	out.TeamMemberCount = int64(len(users.Users))

	return out, nil
}

//===========================================================================
// Dashboard Summary Store Methods
//===========================================================================

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int) (out *models.MainDashboardSummary, err error) {
	var tx *Tx
	// NOTE: we need to use WriteOpts here because in the transaction we may
	// attempt to refresh the dashboard summary.
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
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

type refreshedTime struct {
	sync.RWMutex
	refreshed time.Time
}

var (
	refreshedDashboardSummary              *refreshedTime
	defaultDashboardSummaryRefreshInterval = 5 * time.Minute
)

const (
	concurrentlyRefreshDashboardSummarySQL = "REFRESH MATERIALIZED VIEW CONCURRENTLY dashboard_summary"
	refreshDashboardSummarySQL             = "REFRESH MATERIALIZED VIEW dashboard_summary"
)

// Refreshes the dashboard summary. If the refresh interval is nil or negative
// then the default will be used. Safe to use concurrently.
func (t *Tx) RefreshDashboardSummary(refreshInterval *time.Duration) (err error) {
	if refreshInterval == nil || *refreshInterval < 0*time.Second {
		refreshInterval = &defaultDashboardSummaryRefreshInterval
	}

	refreshedDashboardSummary.RLock()
	if refreshedDashboardSummary.refreshed.Add(*refreshInterval).After(time.Now()) {
		// Refresh due in future; do nothing
		log.Debug().Dur("refresh_interval", *refreshInterval).Time("refreshed", refreshedDashboardSummary.refreshed).Msg("no dashboard summary refresh needed")
		refreshedDashboardSummary.RUnlock()
		return errors.New("no dashboard summary refresh needed")
	}

	refreshedDashboardSummary.RUnlock()
	refreshedDashboardSummary.Lock()
	defer refreshedDashboardSummary.Unlock()
	if refreshedDashboardSummary.refreshed.Add(*refreshInterval).After(time.Now()) {
		// The MV was refreshed in the time it took to swap locks; do nothing
		log.Debug().Dur("refresh_interval", *refreshInterval).Time("refreshed", refreshedDashboardSummary.refreshed).Msg("no dashboard summary refresh needed")
		return errors.New("no dashboard summary refresh needed")
	}

	if _, err = t.Exec(concurrentlyRefreshDashboardSummarySQL); err != nil {
		log.Warn().Err(err).Time("refreshed", refreshedDashboardSummary.refreshed).Msg("could not refresh the dashboard summary mv concurrently")
		// Try the refresh without 'CONCURRENTLY'
		if _, err = t.Exec(refreshDashboardSummarySQL); err != nil {
			log.Warn().Err(err).Time("refreshed", refreshedDashboardSummary.refreshed).Msg("failed to refresh the dashboard summary")
			return dbe(err)
		}
	}
	refreshedDashboardSummary.refreshed = time.Now()
	log.Debug().Dur("refresh_interval", *refreshInterval).Msg("refreshed the dashboard summary")

	return nil
}
