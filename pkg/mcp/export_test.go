package mcp

import "go.rtnl.ai/ulid"

// CachedClientForTest returns the gateway’s cached [Client] for the integration id, or nil.
// External tests (package mcp_test) use this after OAuth connect to assert reconnect behavior.
func CachedClientForTest(id ulid.ULID) *Client {
	gwMu.RLock()
	defer gwMu.RUnlock()
	if gw == nil {
		return nil
	}
	return gw.cache.Get(id)
}
