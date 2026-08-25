package horizon

import "go.rtnl.ai/endeavor/pkg/horizon/types"

// Role is an alias for the dependency-leaf message role type.
type Role = types.Role

// OutputType is an alias for the dependency-leaf output type.
type OutputType = types.OutputType

// Role constants preserve the original root Horizon names.
const (
	RoleUnknown   = types.RoleUnknown
	RoleUser      = types.RoleUser
	RoleSystem    = types.RoleSystem
	RoleDeveloper = types.RoleDeveloper
	RoleAssistant = types.RoleAssistant
	RoleTool      = types.RoleTool
	RoleFunction  = types.RoleFunction
)

// OutputType constants preserve the original root Horizon names.
const (
	OutputUnknown             = types.OutputUnknown
	OutputMessage             = types.OutputMessage
	OutputRefusal             = types.OutputRefusal
	OutputContentFilter       = types.OutputContentFilter
	OutputReasoning           = types.OutputReasoning
	OutputCompaction          = types.OutputCompaction
	OutputImageGeneration     = types.OutputImageGeneration
	OutputMCPCall             = types.OutputMCPCall
	OutputMCPListTools        = types.OutputMCPListTools
	OutputMCPApprovalRequest  = types.OutputMCPApprovalRequest
	OutputMCPApprovalResponse = types.OutputMCPApprovalResponse
	OutputToolCall            = types.OutputToolCall
	OutputToolCallResult      = types.OutputToolCallResult
	OutputToolSearchCall      = types.OutputToolSearchCall
	OutputToolSearchResult    = types.OutputToolSearchResult
	OutputFileSearchCall      = types.OutputFileSearchCall
	OutputFunctionCall        = types.OutputFunctionCall
	OutputFunctionCallResult  = types.OutputFunctionCallResult
	OutputWebSearchCall       = types.OutputWebSearchCall
	OutputComputerCall        = types.OutputComputerCall
	OutputComputerCallResult  = types.OutputComputerCallResult
	OutputCodeInterpreterCall = types.OutputCodeInterpreterCall
	OutputLocalShellCall      = types.OutputLocalShellCall
	OutputLocalShellResult    = types.OutputLocalShellResult
	OutputShellCall           = types.OutputShellCall
	OutputShellResult         = types.OutputShellResult
	OutputApplyPatchCall      = types.OutputApplyPatchCall
	OutputApplyPatchResult    = types.OutputApplyPatchResult
)

// ParseRole preserves the root Horizon parsing helper while the Role
// implementation lives in the dependency-leaf types package.
func ParseRole(value any) (Role, error) {
	return types.ParseRole(value)
}

// ParseOutputType preserves the root Horizon parsing helper while the
// OutputType implementation lives in the dependency-leaf types package.
func ParseOutputType(value any) (OutputType, error) {
	return types.ParseOutputType(value)
}
