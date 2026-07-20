package beacon

// Radish-backed periodic refresh of the Horizon task archive from Beacon.

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
)

// tracer is the OpenTelemetry tracer used for Beacon refresh spans.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon/beacon")

// StartRefresh queues the first Beacon refresh task immediately, then each
// successful run schedules the next with Delay(conf.BeaconTTL).
func StartRefresh(ctx context.Context, queue *radish.TaskManager, reload func() error) (err error) {
	// Retrieve the current Endeavor config.
	var cfg config.Config
	if cfg, err = config.Get(); err != nil {
		return err
	}

	// Extract configuration values.
	tasks := cfg.Tasks
	zipPath := tasks.LoaderPath
	conf := tasks.Beacon

	// Exit early if task loader or Beacon refresh is disabled.
	if !tasks.EnableLoader || !tasks.Beacon.RefreshEnabled() {
		return nil
	}

	// Queue must be provided for scheduling refresh tasks.
	if queue == nil {
		err = ErrNilRefreshQueue
		rlog.ErrorAttrs(ctx, "beacon refresh: cannot schedule", slog.Any("err", err))
		return err
	}

	// Create a new Beacon client for fetching fixtures.
	var client *Client
	if client, err = New(conf); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: could not create client", slog.Any("err", err))
		return err
	}

	// Initialize and queue the first refresh task with a short delay.
	task := newRefreshTask(queue, client, conf, zipPath, reload)
	opts := refreshTaskOptions()
	if err = queue.Delay(60*time.Second, task, opts...); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: could not queue first refresh", slog.Any("err", err))
		return err
	}

	rlog.DebugAttrs(ctx, "beacon refresh: first refresh task queued", slog.String("tasks.zip_path", zipPath))
	return nil
}

type refreshTask struct {
	queue   *radish.TaskManager
	client  *Client
	config  config.BeaconConfig
	zipPath string
	reload  func() error
}

var _ radish.Task = (*refreshTask)(nil)

// Do refreshes the Compass fixture archive, reloads routes, and schedules the next run.
func (t *refreshTask) Do(ctx context.Context) (err error) {
	rlog.DebugAttrs(ctx, "beacon refresh: starting task")
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "beacon.refresh.task",
		trace.WithAttributes(
			attrs.String("tasks.zip_path", t.zipPath),
			attrs.Duration("beacon.refresh.ttl", t.config.BeaconTTL),
		))
	defer func() { spanEnd("beacon refresh task completed", err) }()

	// Attempt to refresh the Compass fixture archive.
	if err = RefreshCompassFixtures(ctx, t.client, t.zipPath); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: fixture refresh failed", slog.Any("err", err), slog.String("tasks.zip_path", t.zipPath))
		return err
	}

	// Reload routes if the reload function is provided.
	if t.reload != nil {
		if err = t.reload(); err != nil {
			rlog.ErrorAttrs(ctx, "beacon refresh: task route reload failed", slog.Any("err", err), slog.String("tasks.zip_path", t.zipPath))
			return err
		}
	}

	// Schedule the next refresh task after the specified TTL.
	if err = t.queue.Delay(t.config.BeaconTTL, newRefreshTask(t.queue, t.client, t.config, t.zipPath, t.reload), refreshTaskOptions()...); err != nil {
		rlog.ErrorAttrs(ctx, "beacon refresh: could not schedule next refresh", slog.Any("err", err))
		return err
	}

	rlog.DebugAttrs(ctx, "beacon refresh: task archive refreshed", slog.String("tasks.zip_path", t.zipPath), slog.Duration("beacon.refresh.ttl", t.config.BeaconTTL))
	return nil
}

// newRefreshTask creates a radish task with the refresh dependencies captured.
func newRefreshTask(queue *radish.TaskManager, client *Client, conf config.BeaconConfig, zipPath string, reload func() error) *refreshTask {
	return &refreshTask{
		queue:   queue,
		client:  client,
		config:  conf,
		zipPath: zipPath,
		reload:  reload,
	}
}

// refreshTaskOptions returns the retry policy for Beacon refresh work.
func refreshTaskOptions() []radish.TaskOption {
	return []radish.TaskOption{
		radish.WithRetries(2), // 3 tries total
		radish.WithBackOff(backoff.NewExponentialBackOff()),
		radish.WithError(ErrRefreshTask),
	}
}
