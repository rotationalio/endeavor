package types

//go:generate enumify -names flowStatusNames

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
