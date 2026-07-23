package mcp

import (
	"context"
	"log/slog"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

const (
	kindRefreshController  = "mcp.refresh.controller"
	kindIntegrationRefresh = "mcp.integration.refresh"
)

// RefreshControllerTask scans integrations and enqueues refresh work.
type RefreshControllerTask struct {
	Startup    bool   `json:"startup"`
	Generation uint64 `json:"generation"`
}

func (t *RefreshControllerTask) Kind() string { return kindRefreshController }

type refreshControllerWorker struct {
	radish.WorkerDefaults[*RefreshControllerTask]
	store *store.Store
}

func (w *refreshControllerWorker) Retry(info *radish.TaskInfo[*RefreshControllerTask]) *radish.Retry {
	if info.Attempts >= 3 {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *refreshControllerWorker) Do(ctx context.Context, info *radish.TaskInfo[*RefreshControllerTask]) (err error) {
	task := info.Task

	if info.Attempts <= 1 && daikon.IsStaleEpoch(task.Generation) {
		rlog.DebugAttrs(ctx, "mcp refresh: skip stale controller task",
			slog.Uint64("generation", task.Generation),
			slog.Uint64("current_generation", daikon.Epoch()),
		)
		return nil
	}

	var cfg config.Config
	if cfg, err = config.Get(); err != nil {
		return err
	}
	mcpCfg := cfg.MCP

	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.refresh.controller")
	defer func() { spanEnd("refresh controller cycle completed", err) }()

	rlog.DebugAttrs(ctx, "started mcp refresh controller task",
		slog.Duration("refresh_controller_interval", mcpCfg.RefreshControllerInterval),
		slog.Duration("integration_refresh_interval", mcpCfg.IntegrationRefreshInterval),
	)

	if info.Attempts <= 1 {
		next := &RefreshControllerTask{Startup: false, Generation: task.Generation}
		if _, err = daikon.Schedule(
			teltrace.DetachContextForAsync(ctx),
			next,
			time.Now().Add(mcpCfg.RefreshControllerInterval),
		); err != nil {
			rlog.ErrorAttrs(ctx, "could not schedule next refresh controller task run", slog.Any("err", err))
			teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.schedule_next_failed")
			return err
		}
	}

	if _, ok := SnapshotGateway(); !ok {
		rlog.DebugAttrs(ctx, "mcp refresh: skip; gateway not initialized")
		teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.skip_no_gateway")
		return nil
	}

	var integrations []*models.Integration
	if integrations, err = w.store.ListIntegrations(ctx, &filter.Filter{}); err != nil {
		rlog.ErrorAttrs(ctx, "could not list the integrations from the store", slog.Any("err", err))
		teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.list_integrations_failed")
		return err
	}
	span.SetAttributes(attrs.Int("mcp.integrations.scanned", len(integrations)))

	for _, integration := range integrations {
		if !shouldQueueIntegrationRefresh(integration, mcpCfg.IntegrationRefreshInterval, task.Startup) {
			continue
		}
		if _, err = daikon.Enqueue(teltrace.DetachContextForAsync(ctx), &IntegrationRefreshTask{
			IntegrationID: integration.ID,
		}); err != nil {
			rlog.ErrorAttrs(ctx, "could not queue integration refresh task",
				slog.Any("err", err),
				slog.String("integration_id", integration.ID.String()),
			)
			teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.queue_refresh_failed", attrs.ULID(resource.Integration, integration.ID))
			continue
		}
	}

	rlog.DebugAttrs(ctx, "completed mcp refresh controller task")
	return nil
}

// IntegrationRefreshTask refreshes one integration from the MCP server.
type IntegrationRefreshTask struct {
	IntegrationID ulid.ULID `json:"integration_id"`
}

func (t *IntegrationRefreshTask) Kind() string { return kindIntegrationRefresh }

type integrationRefreshWorker struct {
	radish.WorkerDefaults[*IntegrationRefreshTask]
	store *store.Store
}

func (w *integrationRefreshWorker) Retry(info *radish.TaskInfo[*IntegrationRefreshTask]) *radish.Retry {
	if info.Attempts >= 1 {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *integrationRefreshWorker) Do(ctx context.Context, info *radish.TaskInfo[*IntegrationRefreshTask]) error {
	r := &integrationRefresher{
		Store:         w.store,
		IntegrationID: info.Task.IntegrationID,
	}
	return r.run(ctx)
}

func registerWorkers(st *store.Store) error {
	if err := daikon.Register(&refreshControllerWorker{store: st}); err != nil {
		return err
	}
	return daikon.Register(&integrationRefreshWorker{store: st})
}
