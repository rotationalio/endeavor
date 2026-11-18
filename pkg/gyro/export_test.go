package gyro

import (
	"context"
	"testing"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
	"go.rtnl.ai/ulid"
)

// NewForTest constructs a runtime without registering background workers.
func NewForTest(st *store.Store, options ...horizon.Option) (*Gyro, error) {
	g := &Gyro{
		db:            st,
		compassRoutes: make(map[string]struct{}),
		releaseRoutes: make(map[string]struct{}),
	}
	var err error
	if g.horizon, err = horizon.New(options...); err != nil {
		return nil, err
	}
	g.handler, err = g.horizon.NewHandler(&runnerFactory{gyro: g})
	return g, err
}

// SetMCPDependenciesForTest supplies execution adapters before a test starts runs.
func (g *Gyro) SetMCPDependenciesForTest(deps MCPDependencies) { g.mcpTools = deps }

// HorizonForTest returns the test runtime's Horizon instance.
func (g *Gyro) HorizonForTest() *horizon.Horizon { return g.horizon }

// SetForTest installs a Gyro singleton and restores the previous value after the test.
func SetForTest(t *testing.T, g *Gyro) {
	t.Helper()
	gyroMu.Lock()
	previous := gyro
	gyro = g
	gyroMu.Unlock()
	t.Cleanup(func() {
		gyroMu.Lock()
		gyro = previous
		gyroMu.Unlock()
	})
}

// RouteForTest returns a task registered in the test Gyro handler.
func RouteForTest(t *testing.T, g *Gyro, route string) (*task.Task, bool) {
	t.Helper()
	return g.handler.Router().Get(route)
}

// RunExperimentGeneratorForTest runs a worker against the test's shared runtime.
func RunExperimentGeneratorForTest(ctx context.Context, g *Gyro, taskID int64, attempts int16, task ExperimentGeneration) error {
	gyroMu.Lock()
	previous := gyro
	gyro = g
	gyroMu.Unlock()
	defer func() {
		gyroMu.Lock()
		gyro = previous
		gyroMu.Unlock()
	}()

	worker := &ExperimentGenerator{}
	return worker.Do(ctx, &radish.TaskInfo[*ExperimentGeneration]{
		TaskMeta: &radishmodels.TaskMeta{ID: taskID, Attempts: attempts},
		Task:     &task,
	})
}

// ExecuteExperimentForTest executes an experiment with st without initializing the
// package singleton. It exposes the execution precondition checks to external tests.
func ExecuteExperimentForTest(ctx context.Context, st *store.Store, etc *models.ExperimentTestCase) (*models.Generation, error) {
	return (&Gyro{db: st}).ExecuteExperiment(ctx, etc)
}

// NewRunnerWithMCPToolsForTest binds tools to a runner for external tests.
func NewRunnerWithMCPToolsForTest(set mcp.ToolSet) (*Runner, []capabilities.Name, error) {
	bindings, err := newMCPBindings(set)
	if err != nil {
		return nil, nil, err
	}
	return &Runner{capabilities: bindings}, append([]capabilities.Name(nil), bindings.names...), nil
}

// NewRunnerWithDependenciesForTest creates a runner with test execution dependencies.
func NewRunnerWithDependenciesForTest(deps MCPDependencies) *Runner {
	return &Runner{gyro: &Gyro{mcpTools: deps}}
}

// NewRunnerWithAttributionForTest creates a runner with experiment attribution set.
func NewRunnerWithAttributionForTest(st *store.Store, generation *models.Generation, modelID ulid.ULID) *Runner {
	return &Runner{gyro: &Gyro{db: st}, generation: generation, modelID: modelID}
}

// ResolveExecutionPolicyForTest resolves execution metadata with an initial policy.
func ResolveExecutionPolicyForTest(initial execution.Kind, tsk *task.Task) (execution.Kind, error) {
	runner := &Runner{kind: initial}
	err := runner.resolveExecutionPolicy(tsk)
	return runner.kind, err
}

func NewRunnerWithStoreForTest(st *store.Store, blob blobs.Store, deps MCPDependencies) *Runner {
	return &Runner{gyro: &Gyro{db: st, blobs: blob, mcpTools: deps}}
}

func RunnerGenerationForTest(r *Runner) *models.Generation { return r.generation }

func BindToolsForTest(r *Runner, ctx context.Context, tsk *task.Task, ids []mcp.ToolID) error {
	return r.bindTools(ctx, tsk, ids)
}

// CapabilityNameForTest exposes MCP alias normalization to external tests.
func CapabilityNameForTest(serverName, toolName string) (capabilities.Name, error) {
	return capabilityName(serverName, toolName)
}

// CapabilityResponseForTest exposes MCP result conversion to external tests.
func CapabilityResponseForTest(result mcp.ToolResult) (capabilities.Response, error) {
	return capabilityResponse(result)
}

// CapabilityErrorForTest exposes safe error conversion to external tests.
func CapabilityErrorForTest(err error) *capabilities.Error {
	return capabilityError(err)
}
