package oauth

import (
	"context"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/errors"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
)

// FlowManager coordinates reusable OAuth clients and durable browser flows.
type FlowManager struct {
	storage storeoauth.Storage
	flows   storeoauth.FlowStore
}

// NewFlowManager constructs a FlowManager over the supplied persistence ports.
func NewFlowManager(storage storeoauth.Storage, flows storeoauth.FlowStore) *FlowManager {
	return &FlowManager{
		storage: storage,
		flows:   flows,
	}
}

// Configure stores or updates an owner's OIDC client configuration.
func (m *FlowManager) Configure(context.Context, Owner, ClientConfig) error {
	// TODO: implement OIDC discovery, registration persistence, and owner binding updates.
	return errors.ErrNotImplemented
}

// Begin creates and persists a browser authorization flow.
func (m *FlowManager) Begin(context.Context, Owner, AuthorizationOptions) (Authorization, error) {
	// TODO: implement discovery, PKCE/state generation, durable flow creation, and URL construction.
	return Authorization{}, errors.ErrNotImplemented
}

// Complete consumes a browser callback and persists the resulting token grant.
func (m *FlowManager) Complete(context.Context, Callback) (Owner, error) {
	// TODO: implement atomic flow claiming, callback validation, token exchange, and token persistence.
	return Owner{}, errors.ErrNotImplemented
}

// Cancel cancels an owner's pending browser flow.
func (m *FlowManager) Cancel(context.Context, Owner, string) error {
	// TODO: implement owner-scoped durable flow cancellation.
	return errors.ErrNotImplemented
}

// Status returns the public status of an owner's browser flow.
func (m *FlowManager) Status(context.Context, Owner, string) (FlowStatusResponse, error) {
	// TODO: implement owner-scoped durable flow status lookup.
	return FlowStatusResponse{}, errors.ErrNotImplemented
}

// HTTPClient returns an authenticated client for an owner's protected resource.
func (m *FlowManager) HTTPClient(context.Context, Owner, string) (*http.Client, error) {
	// TODO: implement token loading/refresh and authenticated HTTP client construction.
	return nil, errors.ErrNotImplemented
}
