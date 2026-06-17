package client

//go:generate enumify -names clientTypeNames

// InferenceType is the type of client used for inference.
type InferenceType uint8

const (
	TypeUnknown InferenceType = iota // Unknown client type
	TypeMock                         // Mock client (in pkg/inference/mock)
	TypeOpenAI                       // OpenAI compatible client (in pkg/horizon/openai)
)

var clientTypeNames = []string{
	"unknown",
	"mock",
	"openai",
}
