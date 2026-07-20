package mcp

import (
	"context"

	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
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

// PersistErrStatusForTest forwards to persistErrStatus for external tests (package mcp_test).
func PersistErrStatusForTest(ctx context.Context, integrationID ulid.ULID, failure error, allowOAuthUpdate bool) (written clienttype.Status, matchedFailure bool, persistErr error) {
	return persistErrStatus(ctx, integrationID, failure, allowOAuthUpdate)
}
