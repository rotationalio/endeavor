package enum

//go:generate enumify -names clientTypeNames

// ClientType is the type of client used for inference or integration.
type ClientType uint8

const (
	ClientTypeUnknown ClientType = iota
	ClientTypeMCP
	ClientTypeInference
)

var clientTypeNames = []string{
	"unknown",
	"mcp",
	"inference",
}
