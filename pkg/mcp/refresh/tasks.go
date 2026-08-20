package refresh

import (
	"context"
	"errors"

	"go.rtnl.ai/radish"
	"go.rtnl.ai/ulid"
)

var (
	errRunnerUnavailable = errors.New("MCP refresh runner is unavailable")
	errQueueUnavailable  = errors.New("MCP refresh task queue is unavailable")
	errTaskMissing       = errors.New("MCP refresh task is missing")
)

//=============================================================================
// Integration Refresh Task
//=============================================================================

// Runner refreshes one integration through the MCP runtime.
type Runner func(context.Context, ulid.ULID) error

// IntegrationRefreshTask asks the worker to refresh one integration.
type IntegrationRefreshTask struct {
	IntegrationID ulid.ULID `json:"integration_id"`
}

// Kind returns the queue name for integration refresh tasks.
func (t *IntegrationRefreshTask) Kind() string {
	return "mcp.integration.refresh"
}

// IntegrationWorker runs one integration refresh through the supplied runner.
type IntegrationWorker struct {
	radish.WorkerDefaults[*IntegrationRefreshTask]
	runner Runner
}

// NewIntegrationWorker creates an integration refresh worker.
func NewIntegrationWorker(runner Runner) *IntegrationWorker {
	return &IntegrationWorker{runner: runner}
}

// Do runs the refresh requested by one integration task.
func (w *IntegrationWorker) Do(ctx context.Context, info *radish.TaskInfo[*IntegrationRefreshTask]) error {
	if w.runner == nil {
		return errRunnerUnavailable
	}
	if info == nil || info.Task == nil {
		return errTaskMissing
	}
	return w.runner(ctx, info.Task.IntegrationID)
}
