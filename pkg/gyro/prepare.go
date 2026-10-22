package gyro

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// prepareAttribution copies task model and modality data to the generation.
func (r *Runner) prepareAttribution(tsk *task.Task) error {
	if r.generation == nil {
		return errors.New("generation attribution is required")
	}
	if err := r.generation.Model.MarshalFrom(tsk.Model); err != nil {
		return fmt.Errorf("save generation model attribution: %w", err)
	}
	if tsk.Input != nil {
		r.generation.InputModality = modality.NullModality{
			Modality: tsk.Input.Modality,
			Valid:    !tsk.Input.Modality.IsZero(),
		}
	}
	if tsk.Output != nil {
		r.generation.OutputModality = modality.NullModality{
			Modality: tsk.Output.Modality,
			Valid:    !tsk.Output.Modality.IsZero(),
		}
	}
	return nil
}

// prepareProvider resolves and validates the provider on a task.
func (r *Runner) prepareProvider(ctx context.Context, tsk *task.Task, modelID ulid.ULID) error {
	var err error
	if !modelID.IsZero() {
		tsk.Provider, err = r.gyro.resolveProvider(ctx, modelID)
		if err != nil {
			return fmt.Errorf("resolve experiment provider: %w", err)
		}
	} else if tsk.Provider == nil || tsk.Provider.IsZero() {
		tsk.Provider, err = r.gyro.RetrieveDefaultProviderConfig(ctx)
	} else {
		err = r.gyro.ResolveProvider(ctx, tsk.Provider)
	}
	if err != nil {
		return fmt.Errorf("prepare task provider: %w", err)
	}

	if err := tsk.Provider.Validate(); err != nil {
		return fmt.Errorf("invalid provider %s: %w", tsk.Provider.ID, err)
	}
	r.providerID = tsk.Provider.ID
	return nil
}

// bindTools loads selected tools and assigns their model-facing names.
func (r *Runner) bindTools(ctx context.Context, tsk *task.Task, ids []mcp.ToolID) error {
	if len(ids) == 0 {
		r.toolSet = nil
		r.capabilities = &capabilitySet{bindings: make(map[capabilities.Name]capabilityBinding)}
		tsk.Capabilities = nil
		return nil
	}
	if r.gyro.mcpTools.Tools == nil || r.gyro.mcpTools.Usage == nil {
		return errors.New("MCP tool execution dependencies are required for selected tools")
	}

	toolSet, err := r.gyro.mcpTools.Tools.LoadTools(ctx, ids)
	if err != nil {
		return fmt.Errorf("load selected MCP tools: %w", err)
	}
	bindings, err := newMCPBindings(toolSet)
	if err != nil {
		return fmt.Errorf("bind selected MCP tools: %w", err)
	}
	r.toolSet = toolSet
	r.capabilities = bindings
	tsk.Capabilities = append([]capabilities.Name(nil), bindings.names...)
	return nil
}

// resolveExecutionPolicy validates the task policy against runner attribution.
func (r *Runner) resolveExecutionPolicy(tsk *task.Task) error {
	kind, err := execution.FromTask(tsk)
	if err != nil {
		return err
	}
	if r.kind != execution.Unresolved && r.kind != kind {
		return fmt.Errorf("task execution kind %q conflicts with runner attribution", kind)
	}
	r.kind = kind
	return nil
}

// prepareExperiment establishes experiment attribution and selected tools.
func (r *Runner) prepareExperiment(ctx context.Context, tsk *task.Task) error {
	if r.generation == nil {
		return errors.New("experiment runner has no generation")
	}
	if r.modelID.IsZero() {
		return errors.New("experiment runner has no model ID")
	}
	if err := r.prepareAttribution(tsk); err != nil {
		return err
	}

	if err := r.prepareProvider(ctx, tsk, r.modelID); err != nil {
		return err
	}

	var err error
	toolIDs := []mcp.ToolID(nil)
	if r.gyro.mcpTools.Selections != nil {
		toolIDs, err = r.gyro.mcpTools.Selections.ExperimentTools(ctx, r.generation.ExperimentID.ULID)
		if err != nil {
			return fmt.Errorf("load experiment MCP tool selection: %w", err)
		}
	}
	return r.bindTools(ctx, tsk, toolIDs)
}

// prepareRelease resolves the persisted release and its independent tool selection.
func (r *Runner) prepareRelease(ctx context.Context, tsk *task.Task) error {
	if tsk.ID.IsZero() {
		return errors.ErrNoReleaseID
	}

	release, err := r.gyro.db.RetrieveRelease(ctx, tsk.ID)
	if err != nil {
		return fmt.Errorf("retrieve release %s: %w", tsk.ID, err)
	}
	if release == nil {
		return fmt.Errorf("release %s was not found", tsk.ID)
	}

	r.generation = &models.Generation{
		ReleaseID: ulid.NullULID{ULID: release.ID, Valid: true},
	}
	if release.ProviderID.Valid {
		tsk.Provider = &provider.Config{ID: release.ProviderID.ULID}
	}
	if err := r.prepareAttribution(tsk); err != nil {
		return err
	}

	toolIDs := []mcp.ToolID(nil)
	if r.gyro.mcpTools.Selections != nil {
		toolIDs, err = r.gyro.mcpTools.Selections.ReleaseTools(ctx, release.ID)
		if err != nil {
			return fmt.Errorf("load release MCP tool selection: %w", err)
		}
	}
	if err := r.bindTools(ctx, tsk, toolIDs); err != nil {
		return err
	}
	return r.prepareProvider(ctx, tsk, ulid.Zero)
}
