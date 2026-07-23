package beacon

// Radish-backed periodic refresh of the Horizon task archive from Beacon.

import (
	"context"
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

const kindBeaconRefresh = "beacon.refresh"

// tracer is the OpenTelemetry tracer used for Beacon refresh spans.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon/beacon")

var (
	initOnce sync.Once
	initErr  error
	reloadFn func() error
	client   *Client

	// Used to track the ID of the refresh task so it can be cancelled on shutdown.
	refreshMu     sync.Mutex
	refreshTaskID int64
)

// Initialize registers the beacon refresh worker when periodic refresh is enabled.
// reload is called after each successful archive refresh to reload Horizon task routes.
func Initialize(reload func() error) error {
	initOnce.Do(func() {
		reloadFn = reload

		var cfg config.Config
		var err error
		if cfg, err = config.Get(); err != nil {
			initErr = err
			return
		}

		if !cfg.Tasks.EnableLoader || !cfg.Tasks.Beacon.RefreshEnabled() {
			return
		}

		if client, err = New(cfg.Tasks.Beacon); err != nil {
			initErr = err
			return
		}

		// TODO: find any scheduled tasks for beacon refresh and cancel them once
		// radish has a way to do this without an id.

		initErr = daikon.Register(&beaconRefreshWorker{})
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

	var id int64
	if id, err = daikon.Schedule(ctx, &BeaconRefreshTask{ZipPath: zipPath}, time.Now().Add(60*time.Second)); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: could not queue first refresh", slog.Any("err", err))
		return err
	}
	setRefreshTaskID(id)

	rlog.DebugAttrs(ctx, "beacon refresh: first refresh task queued", slog.String("tasks.zip_path", zipPath))
	return nil
}

// Shutdown cancels any pending beacon refresh task.
func Shutdown(ctx context.Context) {
	cancelRefreshTask(ctx)
	initOnce = sync.Once{}
	initErr = nil
}

// BeaconRefreshTask refreshes the Compass fixture archive from Beacon.
type BeaconRefreshTask struct {
	ZipPath string `json:"zip_path"`
}

func (t *BeaconRefreshTask) Kind() string { return kindBeaconRefresh }

type beaconRefreshWorker struct {
	radish.WorkerDefaults[*BeaconRefreshTask]
}

func (w *beaconRefreshWorker) Retry(info *radish.TaskInfo[*BeaconRefreshTask]) *radish.Retry {
	if info.Attempts >= 2 {
		return &radish.Retry{Retry: false}
	}
	return nil
}

func (w *beaconRefreshWorker) Do(ctx context.Context, info *radish.TaskInfo[*BeaconRefreshTask]) (err error) {
	task := info.Task
	zipPath := task.ZipPath

	var conf config.BeaconConfig
	if cfg, gerr := config.Get(); gerr != nil {
		return gerr
	} else {
		conf = cfg.Tasks.Beacon
	}

	rlog.DebugAttrs(ctx, "beacon refresh: starting task")
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "beacon.refresh.task",
		trace.WithAttributes(
			attrs.String("tasks.zip_path", zipPath),
			attrs.Duration("beacon.refresh.ttl", conf.TTL),
		))
	defer func() { spanEnd("beacon refresh task completed", err) }()

	if err = RefreshCompassFixtures(ctx, client, zipPath); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: fixture refresh failed", slog.Any("err", err), slog.String("tasks.zip_path", zipPath))
		return err
	}

	if reloadFn != nil {
		if err = reloadFn(); err != nil {
			rlog.ErrorAttrs(ctx, "beacon refresh: task route reload failed", slog.Any("err", err), slog.String("tasks.zip_path", zipPath))
			return err
		}
	}

	var id int64
	if id, err = daikon.Schedule(ctx, &BeaconRefreshTask{ZipPath: zipPath}, time.Now().Add(conf.TTL)); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: could not schedule next refresh", slog.Any("err", err))
		return err
	}
	setRefreshTaskID(id)

	rlog.DebugAttrs(ctx, "beacon refresh: task archive refreshed", slog.String("tasks.zip_path", zipPath), slog.Duration("beacon.refresh.ttl", conf.TTL))
	return nil
}

// setRefreshTaskID sets the ID of the refresh task so it can be cancelled on shutdown.
func setRefreshTaskID(id int64) {
	refreshMu.Lock()
	refreshTaskID = id
	refreshMu.Unlock()
}

// cancelRefreshTask cancels the refresh task so it does not run again on shutdown.
func cancelRefreshTask(ctx context.Context) {
	refreshMu.Lock()
	id := refreshTaskID
	refreshTaskID = 0
	refreshMu.Unlock()
	if id != 0 {
		_ = daikon.Cancel(ctx, id)
	}
}
