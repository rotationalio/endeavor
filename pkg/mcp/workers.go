package mcp

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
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
	taskTries              = 3 // number of times to retry the task before giving up
)

// RefreshControllerTask scans integrations and enqueues refresh work.
type RefreshControllerTask struct {
	Startup bool `json:"startup"`
}

func (t *RefreshControllerTask) Kind() string { return kindRefreshController }

type refreshControllerWorker struct {
	radish.WorkerDefaults[*RefreshControllerTask]
	store *store.Store
}

func (w *refreshControllerWorker) Retry(info *radish.TaskInfo[*RefreshControllerTask]) *radish.Retry {
	if info.Attempts >= taskTries {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *refreshControllerWorker) Do(ctx context.Context, info *radish.TaskInfo[*RefreshControllerTask]) (err error) {
	task := info.Task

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

	defer func() {
		if _, scheduleErr := daikon.ScheduleOnlyOne(ctx, info, &RefreshControllerTask{Startup: false}, time.Now().Add(mcpCfg.RefreshControllerInterval)); scheduleErr != nil {
			if !errors.Is(scheduleErr, daikon.ErrHighlander) {
				rlog.ErrorAttrs(ctx, "could not schedule next refresh controller task run", slog.Any("err", scheduleErr))
				teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.schedule_next_failed")
			} else {
				rlog.DebugAttrs(ctx, "could not schedule next refresh controller task run", slog.Any("err", scheduleErr))
				teltrace.AddSpanEvent(ctx, "mcp.refresh.controller.schedule_next_failed", attribute.Bool("highlander", true))
			}
		}
	}()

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
