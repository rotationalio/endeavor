package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"

	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// A finalizationError means retrying the entire execution could repeat completed
// inference. Workers stop automatic retries and leave the error for reconciliation.
type finalizationError struct{ error }

// Unwrap returns the persistence or accounting failure.
func (e *finalizationError) Unwrap() error { return e.error }

// runnerFactory creates a fresh runner for each Horizon handler request.
type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

// NewRunner creates an unresolved runner.
func (f *runnerFactory) NewRunner(context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro, kind: execution.Unresolved}, nil
}

// newExperimentRunner constructs a runner with trusted experiment attribution.
func newExperimentRunner(g *Gyro, generation *models.Generation, modelID ulid.ULID) *Runner {
	return &Runner{
		gyro:       g,
		kind:       execution.Experiment,
		generation: generation,
		modelID:    modelID,
	}
}

// Runner owns the execution-local state and finalization policy for one Horizon run.
type Runner struct {
	gyro         *Gyro
	kind         execution.Kind
	providerID   ulid.ULID
	modelID      ulid.ULID
	generation   *models.Generation
	persisted    *models.Generation
	toolSet      mcp.ToolSet
	capabilities *capabilitySet
}

var (
	_ horizon.Runner           = (*Runner)(nil)
	_ horizon.ContextProcessor = (*Runner)(nil)
	_ horizon.CapabilityRunner = (*Runner)(nil)
)

// Store and preprocess the context before rendering the prompts.
func (r *Runner) ProcessContext(context prompts.Context) (_ prompts.Context, err error) {
	if r.generation != nil {
		err = r.generation.Context.MarshalFrom(context)
	}
	if err != nil {
		return nil, err
	}
	return context, nil
}
