// Package catalog synchronizes provider model catalogs into the local model registry.
package catalog

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//===============================================
// Worker constants & state
//===============================================

const (
	kindSyncController      = "catalog.sync.controller"
	kindProviderCatalogSync = "catalog.provider.sync"
)

var (
	initOnce  sync.Once
	startOnce sync.Once
	initErr   error
)

//===============================================
// Sync controller worker
//===============================================

// SyncControllerTask scans providers and enqueues catalog sync work.
type SyncControllerTask struct {
	Startup    bool   `json:"startup"`
	Generation uint64 `json:"generation"`
}

func (t *SyncControllerTask) Kind() string { return kindSyncController }

type syncControllerWorker struct {
	radish.WorkerDefaults[*SyncControllerTask]
	store *store.Store
}

func (w *syncControllerWorker) Retry(info *radish.TaskInfo[*SyncControllerTask]) *radish.Retry {
	if info.Attempts >= 3 {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *syncControllerWorker) Do(ctx context.Context, info *radish.TaskInfo[*SyncControllerTask]) (err error) {
	task := info.Task

	if info.Attempts <= 1 && daikon.IsStaleEpoch(task.Generation) {
		rlog.DebugAttrs(ctx, "catalog sync: skip stale controller task",
			slog.Uint64("generation", task.Generation),
			slog.Uint64("current_generation", daikon.Epoch()),
		)
		return nil
	}

	var cfg config.Config
	if cfg, err = config.Get(); err != nil {
		return err
	}
	catalogCfg := cfg.Catalog

	ctx, span, spanEnd := teltrace.StartSpan(ctx, catalogTracer, "catalog.sync.controller")
	defer func() { spanEnd("catalog sync controller cycle completed", err) }()

	if !catalogCfg.SyncEnabled() {
		rlog.DebugAttrs(ctx, "catalog sync: disabled")
		return nil
	}

	rlog.DebugAttrs(ctx, "started catalog sync controller task",
		slog.Duration("sync_controller_interval", catalogCfg.SyncControllerInterval),
		slog.Duration("provider_sync_interval", catalogCfg.ProviderSyncInterval),
	)

	if info.Attempts <= 1 {
		next := &SyncControllerTask{Startup: false, Generation: task.Generation}
		if _, err = daikon.Schedule(
			teltrace.DetachContextForAsync(ctx),
			next,
			time.Now().Add(catalogCfg.SyncControllerInterval),
		); err != nil {
			rlog.ErrorAttrs(ctx, "could not schedule next catalog sync controller task", slog.Any("err", err))
			return err
		}
	}

	var providers []*models.Provider
	if providers, err = w.store.ListProviders(ctx, &filter.Filter{}); err != nil {
		rlog.ErrorAttrs(ctx, "could not list providers from the store", slog.Any("err", err))
		return err
	}
	span.SetAttributes(attrs.Int("catalog.providers.scanned", len(providers)))

	for _, provider := range providers {
		if !shouldQueueProviderSync(provider, catalogCfg.ProviderSyncInterval, task.Startup) {
			continue
		}
		if _, err = daikon.Enqueue(teltrace.DetachContextForAsync(ctx), &ProviderCatalogSyncTask{
			ProviderID: provider.ID,
		}); err != nil {
			rlog.ErrorAttrs(ctx, "could not queue provider catalog sync task",
				slog.Any("err", err),
				slog.String("provider_id", provider.ID.String()),
			)
			continue
		}
	}

	rlog.DebugAttrs(ctx, "completed catalog sync controller task")
	return nil
}

//===============================================
// Provider catalog sync worker
//===============================================

// ProviderCatalogSyncTask syncs one provider catalog into the store.
type ProviderCatalogSyncTask struct {
	ProviderID ulid.ULID `json:"provider_id"`
}

func (t *ProviderCatalogSyncTask) Kind() string { return kindProviderCatalogSync }

type providerCatalogSyncWorker struct {
	radish.WorkerDefaults[*ProviderCatalogSyncTask]
	store *store.Store
}

func (w *providerCatalogSyncWorker) Retry(info *radish.TaskInfo[*ProviderCatalogSyncTask]) *radish.Retry {
	if info.Attempts >= 1 {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *providerCatalogSyncWorker) Do(ctx context.Context, info *radish.TaskInfo[*ProviderCatalogSyncTask]) error {
	r := &providerSyncer{
		Store:      w.store,
		ProviderID: info.Task.ProviderID,
	}
	return r.run(ctx)
}

// EnqueueProviderSync queues an immediate catalog sync for the provider.
func EnqueueProviderSync(ctx context.Context, providerID ulid.ULID) error {
	_, err := daikon.Enqueue(teltrace.DetachContextForAsync(ctx), &ProviderCatalogSyncTask{
		ProviderID: providerID,
	})
	return err
}

//===============================================
// Lifecycle
//===============================================

// registerWorkers registers catalog sync Radish workers with daikon.
func registerWorkers(st *store.Store) error {
	if err := daikon.Register(&syncControllerWorker{store: st}); err != nil {
		return err
	}
	return daikon.Register(&providerCatalogSyncWorker{store: st})
}

// Initialize registers catalog sync workers. Safe to call more than once.
func Initialize(st *store.Store) error {
	initOnce.Do(func() {
		initErr = registerWorkers(st)
	})
	return initErr
}

// Start enqueues the first catalog sync controller task when sync is enabled.
func Start() {
	startOnce.Do(func() {
		cfg, err := config.Get()
		if err != nil {
			panic(err)
		}
		if !cfg.Catalog.SyncEnabled() {
			return
		}

		if _, err := daikon.Enqueue(context.Background(), &SyncControllerTask{Startup: true, Generation: daikon.Epoch()}); err != nil {
			panic(err)
		}
	})
}

// Shutdown invalidates the catalog sync controller epoch.
func Shutdown(ctx context.Context) {
	daikon.BumpEpoch()
}
