package mcp

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
	"go.rtnl.ai/ulid"
)

// CachedClientForTest returns the gateway’s cached [Client] for the integration id, or nil.
// External tests (package mcp_test) use this after OAuth connect to assert reconnect behavior.
func CachedClientForTest(id ulid.ULID) *Client {
	gw, ok := SnapshotGateway()
	if !ok {
		return nil
	}
	return gw.cache.Get(id)
}

// RunIntegrationRefreshForTest runs one integration refresh cycle for external tests.
func RunIntegrationRefreshForTest(ctx context.Context, st *store.Store, integrationID ulid.ULID) error {
	r := &integrationRefresher{Store: st, IntegrationID: integrationID}
	return r.run(ctx)
}

// PersistErrStatusForTest forwards to persistErrStatus for external tests (package mcp_test).
func PersistErrStatusForTest(ctx context.Context, integrationID ulid.ULID, failure error, allowOAuthUpdate bool) (written types.Status, matchedFailure bool, persistErr error) {
	return persistErrStatus(ctx, integrationID, failure, allowOAuthUpdate)
}

// RunRefreshControllerForTest runs the MCP refresh controller worker for external tests.
func RunRefreshControllerForTest(ctx context.Context, st *store.Store, taskID int64, attempts int16, task RefreshControllerTask) error {
	w := &refreshControllerWorker{store: st}
	return w.Do(ctx, &radish.TaskInfo[*RefreshControllerTask]{
		TaskMeta: &radishmodels.TaskMeta{ID: taskID, Attempts: attempts},
		Task:     &task,
	})
}
