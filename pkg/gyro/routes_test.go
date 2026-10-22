package gyro_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/horizon/task"
)

// Route replacement validates the full set before changing registered tasks.
func TestReplaceCompassTasksRetainsRoutesOnFailure(t *testing.T) {
	runtime := newTestGyro(t)
	oldTask := &task.Task{Slug: "old"}
	releaseTask := &task.Task{Slug: "release"}
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"old": oldTask}))
	gyro.AddTask("release", releaseTask)

	err := gyro.ReplaceCompassTasks(map[string]*task.Task{
		"release": {Slug: "collision"},
	})
	require.Error(t, err)
	require.Same(t, oldTask, requireRoute(t, runtime, "old"))
	require.Same(t, releaseTask, requireRoute(t, runtime, "release"))
}

// Route replacement removes obsolete Compass tasks and keeps release routes.
func TestReplaceCompassTasksSwapsRoutes(t *testing.T) {
	runtime := newTestGyro(t)
	oldTask := &task.Task{Slug: "old"}
	releaseTask := &task.Task{Slug: "release"}
	newTask := &task.Task{Slug: "new"}
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"old": oldTask}))
	gyro.AddTask("release", releaseTask)

	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"/new/": newTask}))
	require.Nil(t, route(t, runtime, "old"))
	require.Same(t, newTask, requireRoute(t, runtime, "new"))
	require.Same(t, releaseTask, requireRoute(t, runtime, "release"))
}

// Release route operations do not replace or remove Compass tasks.
func TestReleaseRouteOperationsPreserveCompassTasks(t *testing.T) {
	runtime := newTestGyro(t)
	compassTask := &task.Task{Slug: "compass"}
	releaseTask := &task.Task{Slug: "release"}
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"same": compassTask}))

	gyro.AddTask("same", releaseTask)
	require.Same(t, compassTask, requireRoute(t, runtime, "same"))

	gyro.RemoveTask("same")
	require.Same(t, compassTask, requireRoute(t, runtime, "same"))

	gyro.AddTask("release", releaseTask)
	gyro.RemoveTask("release")
	require.Nil(t, route(t, runtime, "release"))
}

// newTestGyro initializes a route handler and installs it as the test singleton.
func newTestGyro(t *testing.T) *gyro.Gyro {
	t.Helper()
	runtime, err := gyro.NewForTest(nil)
	require.NoError(t, err)
	gyro.SetForTest(t, runtime)
	return runtime
}

// requireRoute returns a registered task or fails the test.
func requireRoute(t *testing.T, runtime *gyro.Gyro, path string) *task.Task {
	t.Helper()
	tsk := route(t, runtime, path)
	require.NotNil(t, tsk)
	return tsk
}

// route returns a registered task or nil when the route is absent.
func route(t *testing.T, runtime *gyro.Gyro, path string) *task.Task {
	t.Helper()
	tsk, ok := gyro.RouteForTest(t, runtime, path)
	if !ok {
		return nil
	}
	return tsk
}
