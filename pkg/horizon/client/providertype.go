package client

//go:generate enumify -names providerTypeNames

// ProviderType identifies the external provider (catalog, pricing, usage, account behavior).
type ProviderType uint8

const (
	ProviderTypeUnknown ProviderType = iota
	ProviderTypeMock
	ProviderTypeOpenAI
	ProviderTypeOpenRouter
	ProviderTypeCustom // API-based custom provider types
)

var providerTypeNames = []string{
	"unknown",
	"mock",
	"openai",
	"openrouter",
	"custom",
}
