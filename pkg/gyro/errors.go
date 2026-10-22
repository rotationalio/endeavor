package gyro

import "go.rtnl.ai/endeavor/pkg/errors"

var (
	ErrCapabilitySetRequired          = errors.New("capability set is required")
	ErrMCPToolSetRequired             = errors.New("MCP tool set is required")
	ErrMCPToolIDRequired              = errors.New("MCP tool ID is required")
	ErrCapabilityLabelEmpty           = errors.New("capability label is empty after normalization")
	ErrCapabilitySchemaObjectRequired = errors.New("input schema must be a JSON object")
	ErrMCPUsageRecorderRequired       = errors.New("MCP usage recorder is required for selected tools")
	ErrReleaseRoutesRequired          = errors.New("release routes and task are required")
	ErrReleaseRouteRequired           = errors.New("release route is required")

	ErrCompassRouteAndTaskRequired          = errors.New("Compass route and task are required")
	ErrGenerationAttributionRequired        = errors.New("generation attribution is required")
	ErrMCPToolExecutionDependenciesRequired = errors.New("MCP tool execution dependencies are required for selected tools")
	ErrExperimentRunnerGenerationRequired   = errors.New("experiment runner has no generation")
	ErrExperimentRunnerModelIDRequired      = errors.New("experiment runner has no model ID")
	ErrRunnerExecutionKindUnresolved        = errors.New("runner execution kind is unresolved")
)
