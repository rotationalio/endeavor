package models

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/task"
)

// ExecutionKindMetadataKey identifies the application execution policy on a task.
const ExecutionKindMetadataKey = "endeavor.execution_kind"

// ExecutionKind identifies an application execution policy.
type ExecutionKind string

const (
	// ExecutionKindExperiment marks an experiment execution.
	ExecutionKindExperiment ExecutionKind = "experiment"
	// ExecutionKindRelease marks a release execution.
	ExecutionKindRelease ExecutionKind = "release"
	// ExecutionKindUsageOnly marks an execution that records usage without a generation.
	ExecutionKindUsageOnly ExecutionKind = "usage-only"
)

// StampExecutionKind sets the execution policy while preserving other metadata.
func StampExecutionKind(tsk *task.Task, kind ExecutionKind) error {
	if tsk == nil {
		return errors.New("task is required")
	}

	switch kind {
	case ExecutionKindExperiment, ExecutionKindRelease, ExecutionKindUsageOnly:
	default:
		return errors.Fmt("unknown execution kind %q", kind)
	}

	tsk.Metadata = tsk.Metadata.Clone()
	if tsk.Metadata == nil {
		tsk.Metadata = make(metadata.Metadata)
	}
	tsk.Metadata[ExecutionKindMetadataKey] = string(kind)
	return nil
}
