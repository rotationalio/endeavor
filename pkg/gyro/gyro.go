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
	"context"
	"sync"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Global accessors for a gyro singleton.
var (
	gyroMu sync.RWMutex
	gyro   *Gyro
)

//============================================================================
// Package Functions
//============================================================================

// Init the gyro singleton with a store to handle database operations. If the gyro
// package is already initialized, it will be cleared and the new store will be used.
func Init(db store.Store) {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	// Clear the original singleton to ensure the garbage collector can reclaim the memory.
	gyro = nil
	gyro = &Gyro{db: db}
}

// Close the gyro singleton so that it can no longer be used.
func Close() {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	// Clear the singleton to ensure the garbage collector can reclaim the memory.
	gyro = nil
}

// Execute the Horizon task against the input using the gyro runner.
func Exec(ctx context.Context, input *horizon.Input, task *horizon.Task) (result *horizon.Result, err error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}

	return gyro.Execute(ctx, input, task)
}

//============================================================================
// Gyro Runner
//============================================================================

// The Gyro type implements the Horizon Runner interface and encapsulates the database
// handling functionality. It can be tested directory or used through the gyro package
// level variables if initialized correctly.
type Gyro struct {
	db store.Store
}

type Runner struct {
	db       store.Store
	provider *client.Provider
}

var (
	_ horizon.Runner = (*Runner)(nil)
)

// Execute the Horizon task against the input using the gyro runner.
func (g *Gyro) Execute(ctx context.Context, input *horizon.Input, task *horizon.Task) (result *horizon.Result, err error) {
	return horizon.Run(ctx, input, task, &Runner{db: g.db})
}

// The prepare method will always be called first allowing the runner to get access
// to the task configuration and to perform any necessary setup. Task validation
// should occur at this step as in general, the runner should error as early as
// possible in the task flow.
//
// Gyro prepares the task by getting the provider and credentials from the database if
// not set on the task itself. It then ensures that a client exists for the provider.
func (r *Runner) Prepare(ctx context.Context, task *horizon.Task) (err error) {
	if task.Provider == nil {
		// Lookup the default provider from the database.
	}

	if r.provider, err = client.NewProvider(*task.Provider); err != nil {
		return err
	}
	return nil
}

// Execute an LLM generation or model inference request to the runner backend.
func (r *Runner) Generate(ctx context.Context, request *horizon.Request) (*horizon.Response, error) {
	return r.provider.Generate(ctx, request)
}

// The finalize method will always be called last allowing the runner to perform any
// necessary cleanup or modify the results of the task execution.
func (r *Runner) Finalize(ctx context.Context, result *horizon.Result) error {
	return nil
}
