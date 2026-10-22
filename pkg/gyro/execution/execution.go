// Package execution defines metadata for Endeavor task execution policies.
package execution

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/task"
)

// MetadataKey identifies the execution policy stored on a Horizon task.
const MetadataKey = "endeavor.execution_kind"

// Kind identifies an Endeavor task execution policy.
type Kind string

const (
	// Unresolved is the runner state before task policy is checked.
	Unresolved Kind = ""
	// Experiment marks an experiment execution.
	Experiment Kind = "experiment"
	// Release marks a release execution.
	Release Kind = "release"
	// UsageOnly marks an execution that records usage without a generation.
	UsageOnly Kind = "usage-only"
)

// Stamp sets a valid execution policy while preserving other task metadata.
func Stamp(tsk *task.Task, kind Kind) error {
	if tsk == nil {
		return errors.New("task is required")
	}

	switch kind {
	case Experiment, Release, UsageOnly:
	default:
		return errors.Fmt("unknown execution kind %q", kind)
	}

	tsk.Metadata = tsk.Metadata.Clone()
	if tsk.Metadata == nil {
		tsk.Metadata = make(metadata.Metadata)
	}
	tsk.Metadata[MetadataKey] = string(kind)
	return nil
}

// FromTask reads and validates the execution policy on a Horizon task.
func FromTask(tsk *task.Task) (Kind, error) {
	if tsk == nil {
		return Unresolved, errors.New("task is required to resolve execution policy")
	}

	value, ok := tsk.Metadata[MetadataKey].(string)
	if !ok || value == "" {
		return Unresolved, errors.New("task execution kind is missing or invalid")
	}

	kind := Kind(value)
	switch kind {
	case Experiment, Release, UsageOnly:
		return kind, nil
	default:
		return Unresolved, errors.Fmt("unknown task execution kind %q", value)
	}
}
