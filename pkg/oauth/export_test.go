package oauth

import store "go.rtnl.ai/endeavor/pkg/store/oauth"

// NewFlowManager constructs an isolated runtime with local HTTP enabled for tests.
func NewFlowManager(storage store.Storage, flows store.FlowStore) *FlowManager {
	return newFlowManager(storage, flows, "http://localhost")
}
