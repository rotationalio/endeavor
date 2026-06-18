package client

//go:generate enumify -names apiTypeNames

// APIType is the Horizon API/request surface used for inference.
type APIType uint8

const (
	APITypeUnknown APIType = iota
	APITypeMock
	APITypeOpenAIResponses
	APITypeOpenAIChatCompletions
)

var apiTypeNames = []string{
	"unknown",
	"mock",
	"oai_responses",
	"oai_completions",
}
