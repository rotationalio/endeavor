package releases

import "go.rtnl.ai/endeavor/pkg/errors"

var (
	ErrAgentNil           = errors.New("release agent is nil")
	ErrEnvironmentNil     = errors.New("release environment is nil")
	ErrEnvironmentVersion = errors.New("environment has an invalid semantic version")
	ErrHorizonSnapshot    = errors.New("release has no usable Horizon snapshot")
	ErrReleaseIDsRequired = errors.New("at least one release ID is required")
	ErrReleaseIDZero      = errors.New("release ID cannot be zero")
	ErrReleaseNil         = errors.New("release is nil")
	ErrStoreRequired      = errors.New("a store is required to export releases")
	ErrTaskNil            = errors.New("release task is nil")
)
