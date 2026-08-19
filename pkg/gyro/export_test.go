package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/radish"
	radishmodels "go.rtnl.ai/radish/models"
)

// RunExperimentGeneratorForTest executes one experiment generation worker task with
// st as the temporary Gyro store. It is available only to external package tests.
func RunExperimentGeneratorForTest(ctx context.Context, st *store.Store, taskID int64, attempts int16, task ExperimentGeneration) error {
	gyroMu.Lock()
	previous := gyro
	gyro = &Gyro{db: st}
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

// RunImageGeneratorForTest executes one Compass image generation worker task with
// st as the temporary Gyro store. It is available only to external package tests.
func RunImageGeneratorForTest(ctx context.Context, st *store.Store, blobStore blobs.Store, imageTask *horizon.Task, taskID int64, attempts int16, task CompassImageGeneration) error {
	gyroMu.Lock()
	previous := gyro
	gyro = &Gyro{db: st, blobs: blobStore, imageTask: imageTask}
	gyroMu.Unlock()
	defer func() {
		gyroMu.Lock()
		gyro = previous
		gyroMu.Unlock()
	}()

	worker := &ImageGenerator{}
	return worker.Do(ctx, &radish.TaskInfo[*CompassImageGeneration]{
		TaskMeta: &radishmodels.TaskMeta{ID: taskID, Attempts: attempts},
		Task:     &task,
	})
}

// ExecuteExperimentForTest executes an experiment with st without initializing the
// package singleton. It exposes the execution precondition checks to external tests.
func ExecuteExperimentForTest(ctx context.Context, st *store.Store, etc *models.ExperimentTestCase) (*models.Generation, error) {
	return (&Gyro{db: st}).ExecuteExperiment(ctx, etc)
}
