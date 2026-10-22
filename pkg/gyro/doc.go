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
