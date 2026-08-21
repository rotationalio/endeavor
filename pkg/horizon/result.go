package horizon

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

//============================================================================
// Result Definition
//============================================================================

// A result is the output of a task execution.
type Result struct {
	Usage        Usage
	LLM          Model
	Output       any
	MimeType     media.Type
	Capabilities Capabilities
	Actions      Actions
	Started      time.Time
	Finished     time.Time
}

// Usage is the model and capability usage information for a task execution.
type Usage struct {
	Invocations      uint64
	InvocationErrors uint64
	ToolCalls        uint64
	ToolErrors       uint64
	InputTokens      int64
	OutputTokens     int64
	TotalTokens      int64
	APICost          float64
	EnergyCost       float64
}

// Returns the duration of the task execution.
func (r *Result) Latency() time.Duration {
	if r.Started.IsZero() || r.Finished.IsZero() {
		return 0
	}
	return r.Finished.Sub(r.Started)
}

//============================================================================
// Actions Log Definition
//============================================================================

// A collection of [Action]s taken during a task execution.
type Actions []*Action

// An action is a single action taken during a task execution, such as a message
// prompt or a capability (tool/resource) call.
type Action struct {
	Name   string // The name of the action (e.g. "tool call", "prompt", etc.)
	Target any    // Can be either a *LLM or a *Capability
	Params JSON   // The parameters sent to the target
	Output JSON   // The output response of the action
	Usage  *Usage // Usage information for the action
}
