package gyro

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/x/rlog"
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

// AddTask registers a release task on the shared Horizon handler.
func AddTask(route string, tsk *task.Task) {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	route = normalizeTaskRoute(route)
	if route == "" || tsk == nil {
		err := errors.New("release route and task are required")
		rlog.ErrorAttrs(context.Background(), "Gyro release route registration failed",
			slog.String("route", route),
			slog.Any("error", err),
		)
		return
	}
	if _, exists := gyro.compassRoutes[route]; exists {
		err := errors.Fmt("release route %q conflicts with a Compass route", route)
		rlog.ErrorAttrs(context.Background(), "Gyro release route registration failed",
			slog.String("route", route),
			slog.Any("error", err),
		)
		return
	}

	gyro.releaseRoutes[route] = struct{}{}
	gyro.handler.Router().Insert(route, tsk)
}

// RemoveTask unregisters a release route from the shared Horizon handler.
func RemoveTask(route string) {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	route = normalizeTaskRoute(route)
	if _, exists := gyro.releaseRoutes[route]; !exists {
		return
	}
	delete(gyro.releaseRoutes, route)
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

	// Prepare the router and normalized task map for Compass tasks.
	router := gyro.handler.Router()
	normalized := make(map[string]*task.Task, len(tasks))
	for route, tsk := range tasks {
		route = normalizeTaskRoute(route)
		if route == "" || tsk == nil {
			return errors.New("Compass route and task are required")
		}
		if _, duplicate := normalized[route]; duplicate {
			return errors.Fmt("duplicate Compass route %q", route)
		}
		if _, exists := gyro.releaseRoutes[route]; exists {
			return errors.Fmt("Compass route %q conflicts with a release route", route)
		}
		normalized[route] = tsk
	}

	// Remove existing Compass routes from the router.
	for route := range gyro.compassRoutes {
		router.Remove(route)
	}

	// Insert new Compass routes into the router.
	gyro.compassRoutes = make(map[string]struct{}, len(normalized))
	for route, tsk := range normalized {
		router.Insert(route, tsk)
		gyro.compassRoutes[route] = struct{}{}
	}
	return nil
}

// normalizeTaskRoute removes surrounding whitespace and slash separators.
func normalizeTaskRoute(route string) string {
	return strings.Trim(strings.TrimSpace(route), "/")
}
