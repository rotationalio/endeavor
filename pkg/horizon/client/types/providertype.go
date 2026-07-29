package types

import (
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
)

//go:generate enumify -names providerTypeNames

// ProviderType identifies the external provider (catalog, pricing, usage, account behavior).
type ProviderType uint8

const (
	ProviderTypeUnknown ProviderType = iota
	ProviderTypeMock
	ProviderTypeOpenAI
	ProviderTypeOpenAICompatible // exactly like OpenAI, but may have different endpoints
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
		// Display Name
		"Unknown",
		"Mock",
		"OpenAI",
		"OpenAI Compatible",
		"OpenRouter",
	},
	// URLs for ProviderTypes: builds on each other from base to endpoints.
	//
	// NOTE: Ensure that there is a closing slash but no opening slash.
	{
		// BaseURL
		"",                             // unknown
		"",                             // mock
		"https://openai.com/",          // openai
		"https://replace.example.com/", // openai_compat
		"https://openrouter.ai/",       // openrouter
	},
	{
		// Informational Link (BaseURL + this)
		"", // unknown
		"", // mock
		"", // openai
		"", // openai_compat
		"", // openrouter
	},
	{
		// Endpoint (BaseURL + this)
		"",        // unknown
		"",        // mock
		"api/v1/", // openai
		"api/v1/", // openai_compat
		"api/v1/", // openrouter
	},
	{
		// CatalogEndpoint (Endpoint + this)
		"",        // unknown
		"",        // mock
		"models/", // openai
		"models/", // openai_compat
		"models/", // openrouter
	},
}

//=============================================================================
// Provider Defaults
//=============================================================================

// Constants for provider type indices
const (
	provIdxDisplay = iota + 1
	provIdxBaseURL
	provIdxLink
	provIdxEndpoint
	provIdxCatalog
)

// Returns a human-friendly provider type name.
func (p ProviderType) DisplayName() string {
	return providerTypeNames[provIdxDisplay][p]
}

// Returns the BaseURL for this provider type. If the provider type
// does not have a default BaseURL, returns the empty string.
func (p ProviderType) BaseURL() string {
	return providerTypeNames[provIdxBaseURL][p]
}

// Returns the informational URL for this provider type. If the provider type
// does not have a default Link, returns the empty string.
func (p ProviderType) Link() string {
	// baseURL + link
	return providerTypeNames[provIdxBaseURL][p] + providerTypeNames[provIdxLink][p]
}

// Returns the endpoint URL for this provider type. If the provider type
// does not have an endpoint, returns the empty string.
func (p ProviderType) Endpoint() string {
	// baseURL + endpoint
	return providerTypeNames[provIdxBaseURL][p] + providerTypeNames[provIdxEndpoint][p]
}

// Returns the catalog URL for this provider type. If the provider type
// does not have a catalog endpoint, returns the empty string.
func (p ProviderType) CatalogURL() string {
	// baseURL + endpoint + catalog
	return providerTypeNames[provIdxBaseURL][p] + providerTypeNames[provIdxEndpoint][p] + providerTypeNames[provIdxCatalog][p]
}

// Returns a list of the supported [types.APIType] for this provider type.
func (p ProviderType) SupportedAPITypes() []APIType {
	switch p {
	case ProviderTypeMock:
		// Mock provider supports all API types, even if not all are implemented.
		return []APIType{
			APITypeOpenAIChatCompletions,
			APITypeOpenAIResponses,
		}
	case ProviderTypeOpenAI, ProviderTypeOpenAICompatible:
		return []APIType{APITypeOpenAIChatCompletions}
	case ProviderTypeOpenRouter:
		return []APIType{APITypeOpenAIChatCompletions}
	default:
		return []APIType{APITypeUnknown}
	}
}

// Returns a list of the supported [auth.Type] for this provider type.
func (p ProviderType) SupportedAuthTypes() []auth.Type {
	switch p {
	case ProviderTypeMock:
		// Mock provider supports all auth types, even if not all are implemented.
		return []auth.Type{
			auth.TypeAPIKey,
			auth.TypeToken,
			auth.TypeBasic,
			auth.TypeOAuth2Client,
			auth.TypeOAuth2Refresh,
			auth.TypeOpenAIOrganization,
			auth.TypeNone,
		}
	case ProviderTypeOpenAI, ProviderTypeOpenAICompatible:
		return []auth.Type{auth.TypeAPIKey, auth.TypeOpenAIOrganization}
	case ProviderTypeOpenRouter:
		return []auth.Type{auth.TypeAPIKey}
	default:
		return []auth.Type{auth.TypeUnknown}
	}
}
