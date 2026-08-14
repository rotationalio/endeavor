package oauth

import storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"

//=============================================================================
// Types
//=============================================================================

// FlowStatus describes the durable state of an authorization flow.
type FlowStatus = storeoauth.FlowStatus

const (
	FlowStatusUnknown = storeoauth.FlowStatusUnknown
	FlowAwaiting      = storeoauth.FlowAwaiting
	FlowCompleting    = storeoauth.FlowCompleting
	FlowSucceeded     = storeoauth.FlowSucceeded
	FlowFailed        = storeoauth.FlowFailed
	FlowCanceled      = storeoauth.FlowCanceled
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
