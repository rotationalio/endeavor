package gyro

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	herrs "go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================
// Horizon Runner CapabilityRunner Implementation
//===========================================================

var _ horizon.CapabilityRunner = (*Runner)(nil)

// Capabilities returns the request-scoped capability provider prepared for the
// current generation.
func (r *Runner) Capabilities() capabilities.Provider {
	return r.capabilities
}

//===========================================================
// Horizon Runner ToolUsageRecorder Implementation
//===========================================================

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
}

//===========================================================
// Horizon Runner GenerationFailureRecorder Implementation
//===========================================================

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

//===========================================================
// Horizon Runner Capabilities Resolver
//===========================================================

// Resolves the request-scoped provider for the current experiment, release, or
// explicit task capability selection.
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
		selection, err := capabilityIDs(task.Capabilities)
		if err != nil {
			return err
		}
		if selection == nil {
			return nil
		}
		scope.Capabilities = selection
	default:
		return nil
	}

	provider, err := r.gyro.capabilities.ResolveProvider(ctx, scope)
	if err != nil {
		return err
	}
	r.capabilities = provider
	return nil
}

// capabilityIDs converts task capability strings into persisted capability
// identifiers for MCP scope resolution.
func capabilityIDs(source *horizon.Capabilities) (*store.CapabilityIDs, error) {
	if source == nil {
		return nil, nil
	}
	out := &store.CapabilityIDs{}
	for _, value := range source.Tools {
		id, err := parseCapabilityID(value)
		if err != nil {
			return nil, err
		}
		out.Tools = append(out.Tools, id)
	}
	for _, value := range source.Resources {
		id, err := parseCapabilityID(value)
		if err != nil {
			return nil, err
		}
		out.Resources = append(out.Resources, id)
	}
	for _, value := range source.Prompts {
		id, err := parseCapabilityID(value)
		if err != nil {
			return nil, err
		}
		out.Prompts = append(out.Prompts, id)
	}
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
		return ulid.ULID{}, fmt.Errorf("%w: capability ID %q", herrs.ErrInvalidID, value)
	}
	return id, nil
}
