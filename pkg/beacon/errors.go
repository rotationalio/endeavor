package beacon

// Sentinel and structured errors for Beacon HTTP and local archive handling.

import (
	"errors"
	"fmt"
)

// Sentinel errors for the Beacon fixture client and refresh scheduler.
var (
	// ErrNotModified indicates Beacon has no newer fixture archive to download.
	ErrNotModified = errors.New("beacon: fixtures not modified")

	// ErrNilRefreshQueue is returned when the refresh queue instance is nil.
	ErrNilRefreshQueue = errors.New("beacon: refresh queue is nil")

	// ErrNilClient is returned when the Beacon client is nil.
	ErrNilClient = errors.New("beacon: client is nil")

	// ErrIncompleteBaseURL is returned when the provided base URL is not complete.
	ErrIncompleteBaseURL = errors.New("beacon: base URL must be complete")

	// ErrRefreshTask is attached to radish retries for the background refresh task.
	ErrRefreshTask = errors.New("beacon: task archive refresh task failed")

	// ErrStartupMissingBeaconConfig is returned when startup needs bootstrap but beacon is not configured.
	ErrStartupMissingBeaconConfig = errors.New("beacon startup ensure: cannot bootstrap task archive without beacon url and basic credentials")
)

// HTTPFetchError is returned when GET /v1/compass returns a non-2xx status other than 304.
type HTTPFetchError struct {
	StatusCode int
	Status     string
}

// Error returns a description of the HTTP fetch failure.
func (e *HTTPFetchError) Error() string {
	return fmt.Sprintf("beacon: task archive request failed: %s", e.Status)
}

// ArchiveError wraps local I/O or validation failures while materializing the task zip.
type ArchiveError struct {
	Op  string
	Err error
}

// Error returns a description of the archive failure.
func (e *ArchiveError) Error() string {
	return "beacon: archive " + e.Op + ": " + e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *ArchiveError) Unwrap() error {
	return e.Err
}
