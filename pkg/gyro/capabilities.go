package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/ulid"
)

var (
	_ horizon.CapabilityRunner        = (*Runner)(nil)
	_ horizon.CapabilityUsageRecorder = (*Runner)(nil)
)

// prepareCapabilities resolves the request-scoped provider for the current
// experiment or release generation.
func (r *Runner) prepareCapabilities(context.Context) error {
	// TODO: Resolve exactly one experiment or release scope through the
	// configured MCP provider factory.
	return nil
}

// Capabilities returns the request-scoped capability provider prepared for the
// current generation.
func (r *Runner) Capabilities() capabilities.Provider {
	return r.capabilityProvider
}

// RecordCapabilityUsage persists usage for an integration.
func (r *Runner) RecordCapabilityUsage(context.Context, ulid.ULID, horizon.CapabilityUsage) error {
	// TODO: Translate capability usage into the integration usage aggregate.
	return errors.ErrNotImplemented
}
