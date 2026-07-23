package mcp

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store"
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
