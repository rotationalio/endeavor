package refresh

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Integration Refresh Worker
//=============================================================================

// An integration refresh task delegates its integration ID to the runtime
// runner without adding queue-specific behavior.
func TestIntegrationWorkerRunsRequestedIntegration(t *testing.T) {
	// Set up a runner that records the task's integration ID.
	integrationID := ulid.MakeSecure()
	var received ulid.ULID
	worker := NewIntegrationWorker(func(_ context.Context, id ulid.ULID) error {
		received = id
		return nil
	})
	info := &radish.TaskInfo[*IntegrationRefreshTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: 1},
		Task:     &IntegrationRefreshTask{IntegrationID: integrationID},
	}

	// Run the queued integration refresh.
	err := worker.Do(context.Background(), info)

	// Assert that the runner receives the exact integration ID from the task.
	require.NoError(t, err)
	require.Equal(t, integrationID, received)
}

// A worker without a runtime runner fails clearly rather than silently losing
// an integration refresh task.
func TestIntegrationWorkerRejectsUnavailableRunner(t *testing.T) {
	// Set up a worker with no configured runtime dependency.
	worker := NewIntegrationWorker(nil)
	info := &radish.TaskInfo[*IntegrationRefreshTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: 1},
		Task:     &IntegrationRefreshTask{IntegrationID: ulid.MakeSecure()},
	}

	// Run the task.
	err := worker.Do(context.Background(), info)

	// Assert that the missing runtime dependency is reported.
	require.ErrorIs(t, err, errRunnerUnavailable)
}
