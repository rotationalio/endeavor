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
	db       *store.Store
	horizon  *horizon.Horizon
	handler  *horizon.Handler
	mcpTools MCPDependencies
}

//============================================================================
// Package Functions
//============================================================================

// Init constructs Gyro execution dependencies. If initialization fails, the
// existing singleton is left unchanged and an error is returned.
func Init(db *store.Store, mcpTools MCPDependencies) (err error) {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	g := &Gyro{db: db, mcpTools: mcpTools}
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
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	gyroMu.Lock()
	defer gyroMu.Unlock()

	gyro.handler.Router().Insert(route, task)
}

// Remove a task from the shared Horizon handler.
func RemoveTask(route string) {
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	gyroMu.Lock()
	defer gyroMu.Unlock()

	gyro.handler.Router().Remove(route)
}
