package mcp

import "go.rtnl.ai/ulid"

// CachedClientForTest returns the gateway’s cached [Client] for the integration id, or nil.
// External tests (package mcp_test) use this after OAuth connect to assert reconnect behavior.
func CachedClientForTest(id ulid.ULID) *Client {
	gw, ok := SnapshotGateway()
	if !ok {
		return nil
	}
	return gw.cache.Get(id)
}
