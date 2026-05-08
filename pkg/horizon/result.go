package horizon

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/media"
)

//============================================================================
// Result Definition
//============================================================================

type Result struct {
	Usage        Usage
	LLM          LLM
	Output       any
	MimeType     media.Type
	Capabilities Capabilities
	Actions      Actions
	Started      time.Time
	Finished     time.Time
}

type Usage struct {
	InputTokens  int64
	OutputTokens int64
	TotalTokens  int64
	APICost      float64
	EnergyCost   float64
}

func (r *Result) Latency() time.Duration {
	if r.Started.IsZero() || r.Finished.IsZero() {
		return 0
	}
	return r.Finished.Sub(r.Started)
}

//============================================================================
// Actions Log Definition
//============================================================================

type Actions []*Action

type Action struct {
	Name   string // The name of the action (e.g. "tool call", "prompt", etc.)
	Target any    // Can be either a *LLM or a *Capability
	Params JSON   // The parameters sent to the target
	Output JSON   // The output response of the action
	Usage  *Usage // Usage information for the action
}
