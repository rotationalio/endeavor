package horizon

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/ulid"
)

// CapabilityRunner exposes the task-scoped capability provider used by
// Horizon after the runner has completed preparation.
type CapabilityRunner interface {
	Capabilities() capabilities.Provider
}

// CapabilityUsage contains usage for capability operations associated with an
// integration. Invocations include tool calls, prompt retrievals, and resource
// reads; token and cost usage belongs to model inference.
type CapabilityUsage struct {
	Invocations uint64
	Errors      uint64
	Latency     time.Duration
}

// CapabilityUsageRecorder persists capability usage for an integration without
// coupling Horizon to a storage implementation.
type CapabilityUsageRecorder interface {
	RecordCapabilityUsage(context.Context, ulid.ULID, CapabilityUsage) error
}
