/*
Package gyro provides the primary Horizon runner for the Endeavor platform.

Gyroscopes provide pilots with a constant, reliable reference of the Earth's horizon,
and this package provides a single entry point to Horizon inferences, ensuring ensuring
a constant, reliable reference to all AI operations.

This package is implemented as a module singleton so that all external packages can
call it directly. It needs to be initialized with a store to handle database operations,
and once done, it will be used to execute all inferencing in Endeavor.
*/
package gyro

import (
	"net/http"
	"strings"
	"sync"

	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/task"
)

var (
	gyroMu sync.RWMutex
	gyro   *Gyro
	tracer = otel.Tracer("go.rtnl.ai/endeavor/gyro")
)

//============================================================================
// Gyro
//============================================================================

// Gyro owns the shared Horizon and Endeavor's execution dependencies.
type Gyro struct {
	db            *store.Store
	horizon       *horizon.Horizon
	handler       *horizon.Handler
	mcpTools      MCPDependencies
	compassRoutes map[string]struct{}
	releaseRoutes map[string]struct{}
}

//============================================================================
// Package Functions
//============================================================================

// Init constructs Gyro execution dependencies. If initialization fails, the
// existing singleton is left unchanged and an error is returned.
func Init(db *store.Store, mcpTools MCPDependencies) (err error) {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	g := &Gyro{
		db:            db,
		mcpTools:      mcpTools,
		compassRoutes: make(map[string]struct{}),
		releaseRoutes: make(map[string]struct{}),
	}
	if g.horizon, err = horizon.New(); err != nil {
		return err
	}
	if g.handler, err = g.horizon.NewHandler(&runnerFactory{gyro: g}); err != nil {
		return err
	}
	gyro = g

	// Register the gyro task workers (note this will happen the first call using sync.Once)
	registerWorkers()
	return nil
}

// Shutdown clears the gyro singleton and resets its task worker registration.
func Shutdown() {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	// Clear the singleton to ensure the garbage collector can reclaim the memory.
	gyro = nil
	registerOnce = sync.Once{}
}

// Horizon returns the initialized singleton's shared Horizon.
func Horizon() (*horizon.Horizon, error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}
	return gyro.horizon, nil
}

// HandleHTTP dispatches the request to the shared Horizon handler.
func HandleHTTP(w http.ResponseWriter, r *http.Request) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	gyro.handler.ServeHTTP(w, r)
}

// Add a task to the shared Horizon handler.
func AddTask(route string, task *task.Task) {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	route = normalizeTaskRoute(route)
	delete(gyro.compassRoutes, route)
	gyro.releaseRoutes[route] = struct{}{}
	gyro.handler.Router().Insert(route, task)
}

// Remove a task from the shared Horizon handler.
func RemoveTask(route string) {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	route = normalizeTaskRoute(route)
	delete(gyro.releaseRoutes, route)
	delete(gyro.compassRoutes, route)
	gyro.handler.Router().Remove(route)
}

// ReplaceCompassTasks publishes a complete Compass route set without exposing
// partial updates.
func ReplaceCompassTasks(tasks map[string]*task.Task) error {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		return errors.ErrGyroNotInitialized
	}

	compassRoutes, err := replaceCompassTasks(
		gyro.handler.Router(),
		gyro.compassRoutes,
		gyro.releaseRoutes,
		tasks,
	)
	if err != nil {
		return err
	}

	gyro.compassRoutes = compassRoutes
	return nil
}

// replaceCompassTasks validates and applies one complete set of Compass routes.
func replaceCompassTasks(router *task.Router, current, releases map[string]struct{}, tasks map[string]*task.Task) (map[string]struct{}, error) {
	normalized := make(map[string]*task.Task, len(tasks))
	for route, tsk := range tasks {
		route = normalizeTaskRoute(route)
		if route == "" || tsk == nil {
			return nil, errors.New("Compass route and task are required")
		}
		if _, duplicate := normalized[route]; duplicate {
			return nil, errors.Fmt("duplicate Compass route %q", route)
		}
		if _, exists := releases[route]; exists {
			return nil, errors.Fmt("Compass route %q conflicts with a release route", route)
		}
		normalized[route] = tsk
	}

	for route := range current {
		router.Remove(route)
	}
	for route, tsk := range normalized {
		router.Insert(route, tsk)
	}

	copy := make(map[string]struct{}, len(normalized))
	for route := range normalized {
		copy[route] = struct{}{}
	}
	return copy, nil
}

// normalizeTaskRoute removes surrounding whitespace and slash separators.
func normalizeTaskRoute(route string) string {
	return strings.Trim(strings.TrimSpace(route), "/")
}
