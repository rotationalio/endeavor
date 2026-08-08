package beacon

import (
	"context"

	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
)

// RunBeaconRefreshForTest runs the beacon refresh worker for external tests.
func RunBeaconRefreshForTest(ctx context.Context, taskID int64, attempts int16, task BeaconRefreshTask) error {
	w := &beaconRefreshWorker{}
	return w.Do(ctx, &radish.TaskInfo[*BeaconRefreshTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: taskID, Attempts: attempts},
		Task:     &task,
	})
}
