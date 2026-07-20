package clienttype

//go:generate enumify -names providerTypeNames

// ProviderType identifies the external provider (catalog, pricing, usage, account behavior).
type ProviderType uint8

const (
	ProviderTypeUnknown ProviderType = iota
	ProviderTypeMock
	ProviderTypeOpenAI
	ProviderTypeOpenAICompatible
	ProviderTypeOpenRouter
)

var providerTypeNames = [][]string{
	{
		"unknown",
		"mock",
		"openai",
		"openai_compat",
		"openrouter",
	},
	{
		"Unknown",
		"Mock",
		"OpenAI",
		"OpenAI Compatible",
		"OpenRouter",
	},
}

// Returns a human-friendly provider type name.
func (p ProviderType) DisplayName() string {
	return providerTypeNames[1][p]
}
