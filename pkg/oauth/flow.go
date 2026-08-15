package oauth

import "go.rtnl.ai/endeavor/pkg/store/oauth/types"

//=============================================================================
// Types
//=============================================================================

// FlowStatus describes the durable state of an authorization flow.
type FlowStatus = types.FlowStatus

const (
	FlowStatusUnknown = types.FlowStatusUnknown
	FlowAwaiting      = types.FlowAwaiting
	FlowCompleting    = types.FlowCompleting
	FlowSucceeded     = types.FlowSucceeded
	FlowFailed        = types.FlowFailed
	FlowCanceled      = types.FlowCanceled
)

// Authorization is the result of beginning an authorization flow.
type Authorization struct {
	FlowID string
	URL    string
}

// Callback contains the browser callback parameters.
type Callback struct {
	State  string
	Code   string
	Issuer string
	Error  string
}

// FlowStatusResponse is the public status of an authorization flow.
type FlowStatusResponse struct {
	Status           FlowStatus
	AuthorizationURL string
	Error            string
}
