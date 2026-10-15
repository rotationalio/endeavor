package mcp

import (
	"context"
	"net"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/horizon/provider"
)

var (
	ErrIntegrationNotFound  = errors.New("mcp: integration not found")
	ErrMCPShutdown          = errors.New("mcp: runtime is unavailable")
	ErrOAuthRequired        = errors.New("mcp: authorization is required")
	ErrOAuthUnavailable     = errors.New("mcp: OAuth flow manager is unavailable")
	ErrOAuthMetadataMissing = errors.New("mcp: OAuth protected-resource metadata is unavailable")
	ErrRegistrationRequired = errors.New("mcp: client registration is required")
	ErrToolCallFailed       = errors.New("mcp: tool call failed")
	ErrToolNotSelected      = errors.New("mcp: tool is not selected")
)

// mapOAuthError turns OAuth setup failures into the small set of actionable
// MCP errors exposed to callers.
func mapOAuthError(err error) error {
	if err == nil {
		return nil
	}
	switch oauth.ActionFor(err) {
	case oauth.ActionRegistration:
		return ErrRegistrationRequired
	case oauth.ActionAuthorization:
		return ErrOAuthRequired
	default:
		if errors.Is(err, errors.ErrNotFound) {
			return ErrOAuthRequired
		}
		return err
	}
}

// integrationStatus maps a refresh result to the status shown for the
// integration. It never includes the underlying error in the status value.
func integrationStatus(err error) provider.Status {
	if err == nil {
		return provider.StatusConnected
	}
	mapped := mapOAuthError(err)
	switch {
	case errors.Is(mapped, ErrOAuthRequired):
		return provider.StatusAuthRequired
	case errors.Is(mapped, ErrRegistrationRequired):
		return provider.StatusRegRequired
	case errors.Is(mapped, context.Canceled),
		errors.Is(mapped, context.DeadlineExceeded),
		errors.As(mapped, new(net.Error)),
		errors.As(mapped, new(*url.Error)):
		return provider.StatusDisconnected
	default:
		return provider.StatusError
	}
}
