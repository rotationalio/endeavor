package gyro

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/horizon/task"
)

// Verifies validation precedes updates.
func TestReplaceCompassTasksRetainsRoutesOnFailure(t *testing.T) {
	router := &task.Router{}
	oldTask := &task.Task{Slug: "old"}
	releaseTask := &task.Task{Slug: "release"}
	router.Insert("old", oldTask)
	router.Insert("release", releaseTask)
	current := map[string]struct{}{"old": {}}
	releases := map[string]struct{}{"release": {}}

	owned, err := replaceCompassTasks(router, current, releases, map[string]*task.Task{
		"release": {Slug: "collision"},
	})
	require.Error(t, err)
	require.Nil(t, owned)
	got, ok := router.Get("old")
	require.True(t, ok)
	require.Same(t, oldTask, got)
	got, ok = router.Get("release")
	require.True(t, ok)
	require.Same(t, releaseTask, got)
}

// Verifies obsolete routes are removed and release routes remain.
func TestReplaceCompassTasksSwapsRoutes(t *testing.T) {
	router := &task.Router{}
	oldTask := &task.Task{Slug: "old"}
	releaseTask := &task.Task{Slug: "release"}
	newTask := &task.Task{Slug: "new"}
	router.Insert("old", oldTask)
	router.Insert("release", releaseTask)

	owned, err := replaceCompassTasks(router,
		map[string]struct{}{"old": {}},
		map[string]struct{}{"release": {}},
		map[string]*task.Task{"/new/": newTask},
	)
	require.NoError(t, err)
	require.Equal(t, map[string]struct{}{"new": {}}, owned)
	_, ok := router.Get("old")
	require.False(t, ok)
	got, ok := router.Get("new")
	require.True(t, ok)
	require.Same(t, newTask, got)
	got, ok = router.Get("release")
	require.True(t, ok)
	require.Same(t, releaseTask, got)
}
