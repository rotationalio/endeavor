// Package gyro runs Endeavor tasks through a shared Horizon handler.
//
// Gyroscopes provide pilots with a constant, reliable reference of the Earth's horizon,
// and this package provides a single entry point to Horizon inferences, ensuring ensuring
// a constant, reliable reference to all AI operations.
//
// Gyro prepares experiment, release, and usage-only tasks, binds selected MCP
// tools to each execution, and saves generation and usage data. Initialize it
// with a store and the application's MCP dependencies in [Init]. [Shutdown]
// clears Gyro's initialized state, so call it when the service is stopping.
//
// Register release tasks with [AddTask] and Compass tasks with
// [ReplaceCompassTasks]. The route sets are kept separate: replacing Compass
// tasks does not remove release routes. Use [RemoveTask] to unregister one
// release route. Pass Horizon HTTP requests to [HandleHTTP].
//
// [Horizon] returns the shared Horizon instance for callers that need to
// register additional Horizon integrations.
package gyro

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"

	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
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
	blobs         blobs.Store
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
func Init(db *store.Store, blobs blobs.Store, mcpTools MCPDependencies) (err error) {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	g := &Gyro{
		db:            db,
		blobs:         blobs,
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

// RegisteredRoute describes a task route currently published in this process.
type RegisteredRoute struct {
	Path      string    `json:"path"`
	Kind      string    `json:"kind"`
	ReleaseID ulid.ULID `json:"release_id,omitzero"`
}

// RegisteredRoutes returns the current release and Compass route snapshot.
func RegisteredRoutes() []RegisteredRoute {
	gyroMu.RLock()
	defer gyroMu.RUnlock()
	if gyro == nil {
		return nil
	}

	routes := make([]RegisteredRoute, 0, len(gyro.releaseRoutes)+len(gyro.compassRoutes))
	for route := range gyro.releaseRoutes {
		registered := RegisteredRoute{Path: route, Kind: "release"}
		if tsk, ok := gyro.handler.Router().Get("/" + route); ok {
			registered.ReleaseID = tsk.ID
		}
		routes = append(routes, registered)
	}
	for route := range gyro.compassRoutes {
		routes = append(routes, RegisteredRoute{Path: route, Kind: "compass"})
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path == routes[j].Path {
			return routes[i].Kind < routes[j].Kind
		}
		return routes[i].Path < routes[j].Path
	})
	return routes
}

// IsRouteRegistered reports whether path is present in this process's route sets.
func IsRouteRegistered(path string) bool {
	path = normalizeTaskRoute(path)
	gyroMu.RLock()
	defer gyroMu.RUnlock()
	if gyro == nil {
		return false
	}
	if _, ok := gyro.releaseRoutes[path]; ok {
		return true
	}
	_, ok := gyro.compassRoutes[path]
	return ok
}

// AddTask registers a release task at each supplied path on the shared handler.
func AddTask(routes []string, tsk *task.Task) error {
	if len(routes) == 0 || tsk == nil {
		return ErrReleaseRoutesRequired
	}

	normalized := make([]string, 0, len(routes))
	unique := make(map[string]struct{}, len(routes))
	for _, route := range routes {
		route = normalizeTaskRoute(route)
		if route == "" {
			return ErrReleaseRouteRequired
		}
		if _, exists := unique[route]; exists {
			continue
		}
		unique[route] = struct{}{}
		normalized = append(normalized, route)
	}

	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	for _, route := range normalized {
		if _, exists := gyro.compassRoutes[route]; exists {
			err := errors.Fmt("release route %q conflicts with a Compass route", route)
			rlog.ErrorAttrs(context.Background(), "Gyro release route registration failed",
				slog.String("route", route),
				slog.Any("error", err),
			)
			return err
		}
	}

	for _, route := range normalized {
		gyro.releaseRoutes[route] = struct{}{}
		gyro.handler.Router().Insert("/"+route, tsk)
	}
	return nil
}

// RemoveTask unregisters each release path from the shared handler.
func RemoveTask(routes []string) {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	for _, route := range routes {
		route = normalizeTaskRoute(route)
		if _, exists := gyro.releaseRoutes[route]; !exists {
			continue
		}
		delete(gyro.releaseRoutes, route)

		gyro.handler.Router().Remove(route)
	}
}

// ReplaceReleaseTasks publishes a complete deployed-release route set atomically.
func ReplaceReleaseTasks(tasks map[string]*task.Task) error {
	gyroMu.Lock()
	defer gyroMu.Unlock()
	if gyro == nil {
		return errors.ErrGyroNotInitialized
	}

	normalized := make(map[string]*task.Task, len(tasks))
	for route, tsk := range tasks {
		route = normalizeTaskRoute(route)
		if route == "" || tsk == nil {
			return ErrReleaseRoutesRequired
		}
		if _, duplicate := normalized[route]; duplicate {
			return errors.Fmt("duplicate release route %q", route)
		}
		if _, exists := gyro.compassRoutes[route]; exists {
			return errors.Fmt("release route %q conflicts with a Compass route", route)
		}
		normalized[route] = tsk
	}

	router := gyro.handler.Router()
	for route := range gyro.releaseRoutes {
		router.Remove(route)
	}

	gyro.releaseRoutes = make(map[string]struct{}, len(normalized))
	for route, tsk := range normalized {
		router.Insert(route, tsk)
		gyro.releaseRoutes[route] = struct{}{}
	}
	return nil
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
			return ErrCompassRouteAndTaskRequired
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
