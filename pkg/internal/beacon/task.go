package beacon

// Radish-backed periodic refresh of the Horizon task archive from Beacon.

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/x/rlog"
)

const (
	kindBeaconRefresh = "beacon.refresh"
	taskTries         = 3 // number of times to retry the task before giving up
)

// tracer is the OpenTelemetry tracer used for Beacon refresh spans.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon/beacon")

var (
	initOnce  sync.Once
	startOnce sync.Once
	initErr   error
	reloadFn  func(*TaskArchive) error
	client    *Client
)

//===============================================
// Refresh worker
//===============================================

// BeaconRefreshTask refreshes the Compass fixture archive from Beacon.
type BeaconRefreshTask struct {
	ZipPath string `json:"zip_path"`
}

// Kind returns the registered Beacon refresh task kind.
func (t *BeaconRefreshTask) Kind() string { return kindBeaconRefresh }

// beaconRefreshWorker refreshes and republishes Beacon task archives.
type beaconRefreshWorker struct {
	radish.WorkerDefaults[*BeaconRefreshTask]
}

// Retry stops automatic retries after the configured attempt limit.
func (w *beaconRefreshWorker) Retry(info *radish.TaskInfo[*BeaconRefreshTask]) *radish.Retry {
	if info.Attempts >= taskTries {
		return &radish.Retry{Retry: false}
	}
	return nil
}

// Do refreshes the archive, publishes its tasks, and schedules the next refresh.
func (w *beaconRefreshWorker) Do(ctx context.Context, info *radish.TaskInfo[*BeaconRefreshTask]) (err error) {
	task := info.Task
	zipPath := task.ZipPath

	var (
		cfg  config.Config
		conf config.BeaconConfig
	)
	if loaded, gerr := config.Get(); gerr != nil {
		return gerr
	} else {
		cfg = loaded
		conf = loaded.Tasks.Beacon
	}

	// The worker remains registered even when refresh is disabled so that
	// persisted tasks from an earlier configuration are consumed cleanly.
	// Do not reschedule them: a zero TTL would otherwise create a hot loop.
	if !cfg.Tasks.EnableLoader || !conf.RefreshEnabled() {
		rlog.DebugAttrs(ctx, "beacon refresh: task ignored; refresh is disabled")
		return nil
	}

	rlog.DebugAttrs(ctx, "beacon refresh: starting task")
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "beacon.refresh.task",
		trace.WithAttributes(
			attrs.String("tasks.zip_path", zipPath),
			attrs.Duration("beacon.refresh.ttl", conf.TTL),
		))
	defer func() { spanEnd("beacon refresh task completed", err) }()

	defer func() {
		if _, scheduleErr := daikon.ScheduleOnlyOne(ctx, info, &BeaconRefreshTask{ZipPath: zipPath}, time.Now().Add(conf.TTL)); scheduleErr != nil {
			if !errors.Is(scheduleErr, daikon.ErrHighlander) {
				rlog.ErrorAttrs(ctx, "beacon refresh: could not schedule next refresh", slog.Any("err", scheduleErr))
			} else {
				rlog.DebugAttrs(ctx, "beacon refresh: another refresh was already scheduled but there can be only one")
			}
		}
	}()

	var loaded *TaskArchive
	if loaded, err = refreshCompassFixtures(ctx, client, zipPath); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: fixture refresh failed", slog.Any("err", err), slog.String("tasks.zip_path", zipPath))
		return err
	}

	if reloadFn != nil {
		if err = reloadFn(loaded); err != nil {
			rlog.ErrorAttrs(ctx, "beacon refresh: task route reload failed", slog.Any("err", err), slog.String("tasks.zip_path", zipPath))
			return err
		}
	}

	rlog.DebugAttrs(ctx, "beacon refresh: task archive refreshed", slog.String("tasks.zip_path", zipPath), slog.Duration("beacon.refresh.ttl", conf.TTL))
	return nil
}

//===============================================
// Lifecycle
//===============================================

// Initialize registers the beacon refresh worker when periodic refresh is enabled.
// reload is called after each successful archive refresh to reload Horizon task routes.
func Initialize(reload func(*TaskArchive) error) error {
	initOnce.Do(func() {
		reloadFn = reload

		var cfg config.Config
		var err error
		if cfg, err = config.Get(); err != nil {
			initErr = err
			return
		}

		client = nil
		if cfg.Tasks.Beacon.RefreshEnabled() {
			if client, err = New(cfg.Tasks.Beacon); err != nil {
				initErr = err
				return
			}
		}

		if initErr = daikon.Register(&beaconRefreshWorker{}); initErr != nil {
			return
		}
	})
	return initErr
}

// Start schedules the first Beacon refresh task. Each successful run schedules
// the next using the configured Beacon TTL.
func Start(ctx context.Context) (err error) {
	var cfg config.Config
	if cfg, err = config.Get(); err != nil {
		return err
	}

	tasks := cfg.Tasks
	zipPath := tasks.LoaderPath

	if !tasks.EnableLoader || !tasks.Beacon.RefreshEnabled() {
		return nil
	}

	startOnce.Do(func() {
		if _, err = daikon.Schedule(ctx, &BeaconRefreshTask{ZipPath: zipPath}, time.Now().Add(60*time.Second), radish.OnlyOneReplace()); err != nil {
			rlog.ErrorAttrs(ctx, "beacon refresh: could not queue first refresh", slog.Any("err", err))
			return
		}

		rlog.DebugAttrs(ctx, "beacon refresh: first refresh task queued", slog.String("tasks.zip_path", zipPath))
	})
	return err
}

// Shutdown resets Beacon worker lifecycle state for application shutdown and tests.
func Shutdown() {
	initOnce = sync.Once{}
	startOnce = sync.Once{}
	initErr = nil
}
