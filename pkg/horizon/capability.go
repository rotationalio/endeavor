package horizon

import (
	"context"
	"log/slog"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// Exposes the task-scoped capability provider used by Horizon (after the runner
// has completed preparation).
type CapabilityRunner interface {
	Capabilities() capabilities.Provider
}

// Contains usage for tool calls associated with an integration.
type ToolUsage struct {
	// Invocations is the number of completed tool calls.
	Invocations uint64
	// Errors is the number of tool calls that returned an error result.
	Errors uint64
	// Latencies contains one latency sample for each tool call.
	Latencies []time.Duration
}

// Persists capability usage for an integration without coupling Horizon to a
// storage implementation.
type ToolUsageRecorder interface {
	RecordToolUsage(context.Context, ulid.ULID, ToolUsage) error
}

// Persists a terminal Horizon failure together with the usage accumulated before
// the failure. Runners may implement this when a tool-loop error occurs before
// Runner.Finalize can receive a normal result.
type GenerationFailureRecorder interface {
	RecordGenerationFailure(context.Context, *Request, Usage, error) error
}

// recordGenerationFailure records a failure when the runner supports it.
func recordGenerationFailure(ctx context.Context, runner Runner, request *Request, usage Usage, generationErr error) {
	recorder, ok := runner.(GenerationFailureRecorder)
	if !ok {
		return
	}
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := recorder.RecordGenerationFailure(persistCtx, request, usage, generationErr); err != nil {
		rlog.WarnAttrs(ctx, "could not record generation failure", slog.Any("err", err))
	}
}
