package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
)

// NewForTest constructs a runtime without registering background workers.
func NewForTest(st *store.Store, options ...horizon.Option) (*Gyro, error) {
	g := &Gyro{db: st}
	var err error
	if g.horizon, err = horizon.New(options...); err != nil {
		return nil, err
	}
	g.handler, err = g.horizon.NewHandler(&runnerFactory{gyro: g})
	return g, err
}

func (g *Gyro) HorizonForTest() *horizon.Horizon { return g.horizon }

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
