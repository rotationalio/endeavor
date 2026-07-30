package endpoints

import "errors"

// ErrNoBaseURL is returned by [New] when [SetBaseURL] has not been called.
var ErrNoBaseURL = errors.New("endpoints: base url is not configured; call SetBaseURL")

// ErrNoComponents is returned when [New] is called without path components.
var ErrNoComponents = errors.New("endpoints: at least one path component is required")

// ErrEmptyPathComponent is returned when a [PathComponent] has neither Slug nor ID.
var ErrEmptyPathComponent = errors.New("endpoints: path component must have a slug and/or id")

// ErrNoCompletePath is returned when components cannot form an all-slug or all-ID path.
var ErrNoCompletePath = errors.New("endpoints: components must provide a complete slug path and/or a complete id path")

// ErrInvalidHorizonPath is returned when a string cannot be parsed as a Horizon task path.
var ErrInvalidHorizonPath = errors.New("endpoints: invalid horizon task path")
