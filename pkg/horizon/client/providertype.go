package client

//go:generate enumify -names providerTypeNames

// ProviderType identifies the external provider (catalog, pricing, usage, account behavior).
type ProviderType uint8

const (
	ProviderTypeUnknown ProviderType = iota
	ProviderTypeMock
	ProviderTypeOpenAI
	ProviderTypeOpenRouter
)

var providerTypeNames = []string{
	"unknown",
	"mock",
	"openai",
	"openrouter",
}
