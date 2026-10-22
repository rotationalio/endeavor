// Package refresh synchronizes stored MCP integration catalogs and refresh state.
package refresh

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Controller Configuration
//=============================================================================

// IntegrationLister returns the integrations that the controller may refresh.
type IntegrationLister func(context.Context) ([]*models.Integration, error)

// ControllerConfig defines the controller and integration refresh intervals.
type ControllerConfig struct {
	RefreshControllerInterval  time.Duration
	IntegrationRefreshInterval time.Duration
	Now                        func() time.Time
}

// now returns the current time from the configured clock.
func (c ControllerConfig) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

//=============================================================================
// Controller Task
//=============================================================================

var errControllerSchedule = errors.New("MCP refresh controller could not schedule next cycle")

// RefreshControllerTask asks the controller to queue refresh work for due integrations.
type RefreshControllerTask struct{}

// Kind returns the queue name for controller tasks.
func (t *RefreshControllerTask) Kind() string {
	return "mcp.refresh.controller"
}

// ControllerWorker queues due integration refreshes and schedules the next cycle.
type ControllerWorker struct {
	radish.WorkerDefaults[*RefreshControllerTask]
	lister         IntegrationLister
	config         ControllerConfig
	enqueueRefresh func(context.Context, ulid.ULID) error
	scheduleNext   func(context.Context, *radish.TaskInfo[*RefreshControllerTask], time.Time) error
}

// NewControllerWorker creates a controller worker with the supplied dependencies.
func NewControllerWorker(lister IntegrationLister, config ControllerConfig) *ControllerWorker {
	return &ControllerWorker{
		lister:         lister,
		config:         config,
		enqueueRefresh: enqueueIntegrationRefresh,
		scheduleNext:   scheduleControllerRefresh,
	}
}

// Retry disables retries for controller work, except when scheduling the next
// controller cycle fails. Returning nil delegates that case to Radish's policy.
func (w *ControllerWorker) Retry(info *radish.TaskInfo[*RefreshControllerTask]) *radish.Retry {
	if info != nil && info.TaskMeta != nil && len(info.Errors) > 0 {
		lastError := info.Errors[len(info.Errors)-1].Error
		if strings.HasPrefix(lastError, errControllerSchedule.Error()) {
			return nil
		}
	}
	return &radish.Retry{Retry: false}
}

// Do queues refreshes for due integrations and schedules the next controller run.
func (w *ControllerWorker) Do(ctx context.Context, info *radish.TaskInfo[*RefreshControllerTask]) (err error) {
	if w.lister == nil {
		return errRunnerUnavailable
	}
	if info == nil || info.Task == nil {
		return errTaskMissing
	}
	if w.enqueueRefresh == nil || w.scheduleNext == nil {
		return errQueueUnavailable
	}
	if w.config.RefreshControllerInterval <= 0 || w.config.IntegrationRefreshInterval <= 0 {
		return errors.New("MCP refresh controller intervals must be positive")
	}

	now := w.config.now()
	defer func() {
		scheduleErr := w.scheduleNext(ctx, info, now.Add(w.config.RefreshControllerInterval))
		if scheduleErr == nil || errors.Is(scheduleErr, daikon.ErrHighlander) {
			return
		}
		rlog.ErrorAttrs(ctx, "could not schedule next MCP refresh controller task",
			slog.Any("error", scheduleErr),
		)
		if err == nil {
			err = fmt.Errorf("%w: %w", errControllerSchedule, scheduleErr)
		}
	}()

	integrations, err := w.lister(ctx)
	if err != nil {
		return err
	}
	for _, integration := range integrations {
		if !shouldQueueIntegrationRefresh(integration, w.config.IntegrationRefreshInterval, now) {
			continue
		}
		if err := w.enqueueRefresh(ctx, integration.ID); err != nil {
			return err
		}
	}
	return nil
}

// enqueueIntegrationRefresh adds one integration refresh task to the task queue.
func enqueueIntegrationRefresh(ctx context.Context, integrationID ulid.ULID) error {
	_, err := daikon.Enqueue(ctx, &IntegrationRefreshTask{IntegrationID: integrationID})
	return err
}

// scheduleControllerRefresh schedules the next controller task when none awaits.
func scheduleControllerRefresh(ctx context.Context, info *radish.TaskInfo[*RefreshControllerTask], executeAfter time.Time) error {
	_, err := daikon.ScheduleOnlyOne(ctx, info, &RefreshControllerTask{}, executeAfter)
	return err
}

// shouldQueueIntegrationRefresh reports whether an integration is due for a refresh.
func shouldQueueIntegrationRefresh(integration *models.Integration, interval time.Duration, now time.Time) bool {
	if integration == nil {
		return false
	}

	switch integration.Status {
	case provider.StatusDisabled, provider.StatusAuthRequired, provider.StatusRegRequired:
		return false
	case provider.StatusUnknown, provider.StatusPending, provider.StatusInitializing:
		return true
	}

	return integration.LastRefresh.IsZero() || !now.Before(integration.LastRefresh.Time().Add(interval))
}
