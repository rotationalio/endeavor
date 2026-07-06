package postgres

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// Dashboard Summary Transaction Methods
//===========================================================================

const (
	mainDashboardAggregationSQL = "SELECT COALESCE(SUM(api_cost), 0) AS api_cost, COALESCE(SUM(energy_cost), 0) AS energy_cost, COALESCE(SUM(generation_count), 0) AS generation_count, COALESCE(SUM(input_tokens), 0) AS input_tokens, COALESCE(SUM(output_tokens), 0) AS output_tokens, COALESCE(SUM(total_tokens), 0) AS total_tokens, COALESCE(SUM(total_latency), 0) AS total_latency, COALESCE(MIN(min_latency), 0) AS min_latency, COALESCE(MAX(max_latency), 0) AS max_latency, COALESCE((SUM(total_latency)/SUM(generation_count))::BIGINT, 0) AS avg_latency FROM dashboard_summary_v1"
)

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int) (out *models.MainDashboardSummary, err error) {
	_, spanEnd := t.Span("retrieveMainDashboardSummary", teltrace.EndeavorInt("dashboard.num_newest_agents", numNewestAgents))
	defer func() { spanEnd("retrieved main dashboard summary", err) }()

	// Ensure that the summary is sometimes refreshed when it is retrieved. This
	// is important because some generations would otherwise not be counted
	// because they were generated within the refresh interval of a previous
	// refresh and this refresh function is only called here and when certain
	// store events occur.
	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "RetrieveMainDashboardSummary"),
			slog.Any("err", err),
		)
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

// RefreshDashboardSummary immediately refreshes the dashboard summary materialized view.
func (s *Store) RefreshDashboardSummary(ctx context.Context) error {
	tx, err := s.BeginTx(ctx, WriteOpts)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	instantRefreshInterval := 0 * time.Second
	if err := tx.RefreshDashboardSummary(&instantRefreshInterval); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

//===========================================================================
// Dashboard Summary Refresh
//===========================================================================

type refreshedTime struct {
	sync.RWMutex
	refreshed time.Time
}

var (
	errDashboardSummaryRefreshSkipped      = errors.New("no dashboard summary refresh needed") // returned when the materialized view did not need a refresh yet; it is not a failure for span status.
	refreshedDashboardSummary              *refreshedTime
	defaultDashboardSummaryRefreshInterval = 5 * time.Minute
)

const (
	concurrentlyRefreshDashboardSummarySQL = "REFRESH MATERIALIZED VIEW CONCURRENTLY dashboard_summary_v1"
	refreshDashboardSummarySQL             = "REFRESH MATERIALIZED VIEW dashboard_summary_v1"
)

// Refreshes the dashboard summary. If the refresh interval is nil or negative
// then the default will be used. Safe to use concurrently.
func (t *Tx) RefreshDashboardSummary(refreshInterval *time.Duration) (err error) {
	span, spanEnd := t.Span("refreshDashboardSummary")
	defer func() {
		if errors.Is(err, errDashboardSummaryRefreshSkipped) {
			span.SetAttributes(
				teltrace.EndeavorBool("dashboard_summary.skipped", true),
			)
			spanEnd("dashboard summary refresh skipped", nil)
			return
		}
		if err == nil {
			span.SetAttributes(teltrace.EndeavorBool("dashboard_summary.refreshed", true))
		}
		spanEnd("refreshed dashboard summary", err)
	}()

	if refreshInterval == nil || *refreshInterval < 0*time.Second {
		refreshInterval = &defaultDashboardSummaryRefreshInterval
	}

	refreshedDashboardSummary.RLock()
	if refreshedDashboardSummary.refreshed.Add(*refreshInterval).After(time.Now()) {
		// Refresh due in future; do nothing
		rlog.DebugAttrs(t.ctx, "no dashboard summary refresh needed",
			slog.Duration("refresh_interval", *refreshInterval),
			slog.Time("refreshed", refreshedDashboardSummary.refreshed),
		)
		refreshedDashboardSummary.RUnlock()
		return errDashboardSummaryRefreshSkipped
	}

	refreshedDashboardSummary.RUnlock()
	refreshedDashboardSummary.Lock()
	defer refreshedDashboardSummary.Unlock()
	if refreshedDashboardSummary.refreshed.Add(*refreshInterval).After(time.Now()) {
		// The MV was refreshed in the time it took to swap locks; do nothing
		rlog.DebugAttrs(t.ctx, "no dashboard summary refresh needed",
			slog.Duration("refresh_interval", *refreshInterval),
			slog.Time("refreshed", refreshedDashboardSummary.refreshed),
		)
		return errDashboardSummaryRefreshSkipped
	}

	if _, err = t.Exec(concurrentlyRefreshDashboardSummarySQL); err != nil {
		rlog.WarnAttrs(t.ctx, "could not refresh the dashboard summary mv concurrently",
			slog.Any("err", err),
			slog.Time("refreshed", refreshedDashboardSummary.refreshed),
		)
		teltrace.AddSpanEvent(t.ctx, "dashboard_summary.refresh_concurrent_failed",
			teltrace.EndeavorString("error", err.Error()),
		)
		// Try the refresh without 'CONCURRENTLY'
		if _, err = t.Exec(refreshDashboardSummarySQL); err != nil {
			rlog.WarnAttrs(t.ctx, "failed to refresh the dashboard summary",
				slog.Any("err", err),
				slog.Time("refreshed", refreshedDashboardSummary.refreshed),
			)
			teltrace.AddSpanEvent(t.ctx, "dashboard_summary.refresh_failed",
				teltrace.EndeavorString("error", err.Error()),
			)
			return dbe(err)
		}
		span.SetAttributes(teltrace.EndeavorBool("dashboard_summary.concurrent", false))
	} else {
		span.SetAttributes(teltrace.EndeavorBool("dashboard_summary.concurrent", true))
	}
	refreshedDashboardSummary.refreshed = time.Now()
	rlog.DebugAttrs(t.ctx, "refreshed the dashboard summary",
		slog.Duration("refresh_interval", *refreshInterval),
	)

	return nil
}
