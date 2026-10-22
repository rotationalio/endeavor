package execution

import "go.rtnl.ai/endeavor/pkg/errors"

var (
	ErrTaskRequired                    = errors.New("task is required")
	ErrTaskRequiredForPolicyResolution = errors.New("task is required to resolve execution policy")
	ErrExecutionKindMissingOrInvalid   = errors.New("task execution kind is missing or invalid")
)
