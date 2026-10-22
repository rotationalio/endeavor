package gyro_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// Route replacement validates the full set before changing registered tasks.
func TestReplaceCompassTasksRetainsRoutesOnFailure(t *testing.T) {
	runtime := newTestGyro(t)
	oldTask := &task.Task{Slug: "old"}
	releaseTask := &task.Task{Slug: "release"}
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"old": oldTask}))
	require.NoError(t, gyro.AddTask([]string{"release"}, releaseTask))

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
	require.NoError(t, gyro.AddTask([]string{"release"}, releaseTask))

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
	require.ErrorIs(t, gyro.AddTask(nil, releaseTask), gyro.ErrReleaseRoutesRequired)
	require.ErrorIs(t, gyro.AddTask([]string{""}, releaseTask), gyro.ErrReleaseRouteRequired)
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"same": compassTask}))

	require.Error(t, gyro.AddTask([]string{"same"}, releaseTask))
	require.Same(t, compassTask, requireRoute(t, runtime, "same"))

	gyro.RemoveTask([]string{"same"})
	require.Same(t, compassTask, requireRoute(t, runtime, "same"))

	require.NoError(t, gyro.AddTask([]string{"release"}, releaseTask))
	gyro.RemoveTask([]string{"release"})
	require.Nil(t, route(t, runtime, "release"))
}

// Release registration checks all aliases before publishing any route.
func TestAddTaskRegistersRoutesAtomically(t *testing.T) {
	runtime := newTestGyro(t)
	compassTask := &task.Task{Slug: "compass"}
	releaseTask := &task.Task{Slug: "release"}
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"staging/agent/task/1.0.0": compassTask}))

	routes := []string{"agent/task/1.0.0", "staging/agent/task/1.0.0"}
	err := gyro.AddTask(routes, releaseTask)
	require.ErrorContains(t, err, "conflicts with a Compass route")
	require.Nil(t, route(t, runtime, routes[0]))
	require.Same(t, compassTask, requireRoute(t, runtime, routes[1]))

	require.NoError(t, gyro.ReplaceCompassTasks(nil))
	require.NoError(t, gyro.AddTask(routes, releaseTask))
	require.Same(t, releaseTask, requireRoute(t, runtime, routes[0]))
	require.Same(t, releaseTask, requireRoute(t, runtime, routes[1]))

	gyro.RemoveTask(routes)
	require.Nil(t, route(t, runtime, routes[0]))
	require.Nil(t, route(t, runtime, routes[1]))
}

// Release route replacement validates the full set before publishing it.
func TestReplaceReleaseTasks(t *testing.T) {
	runtime := newTestGyro(t)
	first := &task.Task{Slug: "first"}
	next := &task.Task{Slug: "next"}
	compassTask := &task.Task{Slug: "compass"}

	require.NoError(t, gyro.ReplaceReleaseTasks(map[string]*task.Task{
		"agent/task/1.0.0": first,
		"agent/task":       first,
	}))
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{"blocked": compassTask}))

	err := gyro.ReplaceReleaseTasks(map[string]*task.Task{
		"agent/task/2.0.0": next,
		"blocked":          next,
	})
	require.ErrorContains(t, err, "conflicts with a Compass route")
	require.Same(t, first, requireRoute(t, runtime, "agent/task/1.0.0"))
	require.Same(t, first, requireRoute(t, runtime, "agent/task"))
	require.Same(t, compassTask, requireRoute(t, runtime, "blocked"))

	require.NoError(t, gyro.ReplaceCompassTasks(nil))
	require.NoError(t, gyro.ReplaceReleaseTasks(map[string]*task.Task{"agent/task/2.0.0": next}))
	require.Nil(t, route(t, runtime, "agent/task/1.0.0"))
	require.Nil(t, route(t, runtime, "agent/task"))
	require.Same(t, next, requireRoute(t, runtime, "agent/task/2.0.0"))
}

// Verify RegisteredRoutes and IsRouteRegistered.
func TestRegisteredRoutesSnapshot(t *testing.T) {
	newTestGyro(t)
	releaseID := ulid.Make()
	require.NoError(t, gyro.ReplaceReleaseTasks(map[string]*task.Task{
		"weather/city-summary/1.0.3": {ID: releaseID, Slug: "city-summary"},
	}))
	require.NoError(t, gyro.ReplaceCompassTasks(map[string]*task.Task{
		"agent/compass-task": {Slug: "compass-task"},
	}))

	require.Equal(t, []gyro.RegisteredRoute{
		{Path: "agent/compass-task", Kind: "compass"},
		{Path: "weather/city-summary/1.0.3", Kind: "release", ReleaseID: releaseID},
	}, gyro.RegisteredRoutes())
	require.True(t, gyro.IsRouteRegistered("/weather/city-summary/1.0.3/"))
	require.False(t, gyro.IsRouteRegistered("weather/missing/1.0.3"))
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
