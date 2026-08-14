package oauth

//=============================================================================
// Flow Status
//=============================================================================

//go:generate enumify -names flowStatusNames

// FlowStatus identifies the durable state of an OAuth browser flow.
type FlowStatus uint8

const (
	FlowStatusUnknown FlowStatus = iota
	FlowAwaiting
	FlowCompleting
	FlowSucceeded
	FlowFailed
	FlowCanceled
)

var flowStatusNames = []string{
	"unknown",
	"awaiting",
	"completing",
	"succeeded",
	"failed",
	"canceled",
}
