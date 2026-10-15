package gyro

import (
	"fmt"

	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/ulid"
)

//===========================================================
// Horizon Runner CapabilityRunner Implementation
//===========================================================

// TODO: Implement LookupCapabilities and ExecuteCapability methods.
//var _ horizon.CapabilityRunner = (*Runner)(nil)

//===========================================================
// Horizon Runner ToolUsageRecorder Implementation
//===========================================================

/*
var _ horizon.ToolUsageRecorder = (*Runner)(nil)

// RecordToolUsage persists tool usage for an integration.
func (r *Runner) RecordToolUsage(ctx context.Context, integrationID ulid.ULID, usage horizon.ToolUsage) error {
	if r.gyro == nil || r.gyro.db == nil {
		return errors.ErrNotImplemented
	}
	if integrationID.IsZero() {
		return fmt.Errorf("capability usage integration ID is required")
	}

	delta := &models.Usage{
		Invocations: usage.Invocations,
		Errors:      usage.Errors,
	}
	for _, latency := range usage.Latencies {
		delta.Latency.Update(latency)
	}
	return r.gyro.db.RecordToolUsage(ctx, integrationID, delta)
}*/

//===========================================================
// Horizon Runner GenerationFailureRecorder Implementation
//===========================================================

/*
var _ horizon.GenerationFailureRecorder = (*Runner)(nil)

// RecordGenerationFailure persists a terminal tool-loop failure when Horizon
// cannot call Runner.Finalize with a normal result.
func (r *Runner) RecordGenerationFailure(ctx context.Context, request *horizon.Request, usage horizon.Usage, generationErr error) error {
	if r.generation == nil || r.gyro == nil || r.gyro.db == nil {
		return nil
	}
	// Runner.Generate persists first-attempt failures immediately. Later
	// failures are persisted here so accumulated Horizon usage is retained.
	if r.generationPersisted {
		return nil
	}

	r.generation.Error = sql.NullString{String: generationErr.Error(), Valid: true}
	r.generation.Invocations = sql.NullInt64{Int64: int64(usage.Invocations), Valid: usage.Invocations > 0}
	r.generation.ToolCalls = sql.NullInt64{Int64: int64(usage.ToolCalls), Valid: usage.ToolCalls > 0}
	r.generation.InputTokens = sql.NullInt64{Int64: usage.InputTokens, Valid: usage.InputTokens > 0}
	r.generation.OutputTokens = sql.NullInt64{Int64: usage.OutputTokens, Valid: usage.OutputTokens > 0}
	r.generation.TotalTokens = sql.NullInt64{Int64: usage.TotalTokens, Valid: usage.TotalTokens > 0}
	r.generation.APICost = sql.NullFloat64{Float64: usage.APICost, Valid: usage.APICost > 0}
	r.generation.EnergyCost = sql.NullFloat64{Float64: usage.EnergyCost, Valid: usage.EnergyCost > 0}

	if err := r.gyro.db.CreateGeneration(ctx, r.generation); err != nil {
		return err
	}
	r.generationPersisted = true
	if r.inference == nil {
		return errors.ErrNotImplemented
	}
	model := ""
	if request != nil {
		model = request.Model
	}
	return r.gyro.db.RecordUsage(ctx, r.generation, r.inference.Config().ID.String(), model)
}
*/

//===========================================================
// Horizon Runner Capabilities Resolver
//===========================================================

// Resolves the request-scoped provider for the current experiment, release, or
// explicit task capability selection.
/*
func (r *Runner) resolveCapabilities(ctx context.Context, task *horizon.Task) error {
	r.capabilities = nil
	if r.gyro == nil || r.gyro.capabilities == nil {
		return nil
	}

	scope := mcp.ProviderScope{}
	switch {
	case r.generation != nil && r.generation.ExperimentID.Valid:
		scope.ExperimentID = r.generation.ExperimentID
	case r.generation != nil && r.generation.ReleaseID.Valid:
		scope.ReleaseID = r.generation.ReleaseID
	case task != nil && task.Capabilities != nil:
		// TODO: Add capabilities to the scope
	default:
		return nil
	}

	provider, err := r.gyro.capabilities.ResolveProvider(ctx, scope)
	if err != nil {
		return err
	}
	r.capabilities = provider
	return nil
}*/

// capabilityIDs converts task capability strings into persisted capability
// identifiers for MCP scope resolution.
func capabilityIDs(source *capabilities.Name) (*store.CapabilityIDs, error) {
	if source == nil {
		return nil, nil
	}
	out := &store.CapabilityIDs{}
	// TODO: Add tools, resources, and prompts to the store.CapabilityIDs.
	if len(out.Tools) == 0 && len(out.Resources) == 0 && len(out.Prompts) == 0 {
		return nil, nil
	}
	return out, nil
}

// parseCapabilityID parses one task capability identifier and annotates invalid
// values with the capability-specific validation error.
func parseCapabilityID(value string) (ulid.ULID, error) {
	id, err := ulid.Parse(value)
	if err != nil {
		return ulid.ULID{}, fmt.Errorf("capability ID %q", value)
	}
	return id, nil
}
