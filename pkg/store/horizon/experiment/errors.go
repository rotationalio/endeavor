package experiment

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

var (
	ErrAgentNil                = errors.New("experiment agent is nil")
	ErrExperimentIDsRequired   = errors.New("at least one experiment ID is required")
	ErrExperimentIDZero        = errors.New("experiment ID cannot be zero")
	ErrExperimentNil           = errors.New("experiment is nil")
	ErrExperimentNotExportable = errors.New("experiment is not in an exportable state")
	ErrStoreRequired           = errors.New("a store is required to export experiments")
	ErrTaskNil                 = errors.New("experiment task is nil")
)

// NotExportableError identifies an Experiment whose status cannot be exported.
type NotExportableError struct {
	ID     ulid.ULID
	Status enum.ExperimentStatus
}

func (e *NotExportableError) Error() string {
	return fmt.Sprintf("%s: experiment %s has status %s", ErrExperimentNotExportable, e.ID, e.Status)
}

func (e *NotExportableError) Unwrap() error {
	return ErrExperimentNotExportable
}
