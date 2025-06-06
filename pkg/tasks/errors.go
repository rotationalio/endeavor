package tasks

import "errors"

var (
	ErrTaskFailed = errors.New("async task failed")
)
