package types

//go:generate enumify -names apiTypeNames

// APIType is the Horizon API/request surface used for inference.
type APIType uint8

const (
	APITypeUnknown APIType = iota
	APITypeMock
	APITypeOpenAIResponses
	APITypeOpenAIChatCompletions
	APITypeOpenAIImages
)

var apiTypeNames = [][]string{
	{
		"unknown",
		"mock",
		"oai_responses",
		"oai_completions",
		"oai_images",
	},
	{
		"Unknown",
		"Mock",
		"OpenAI Responses",
		"OpenAI Chat Completions",
		"OpenAI Images",
	},
}

// Returns a human-friendly API type name.
func (a APIType) DisplayName() string {
	return apiTypeNames[1][a]
}
