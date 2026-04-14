package client

// ProtectedResourceMetadata carries a subset of RFC 9728 fields.
type ProtectedResourceMetadata struct {
	// Resource is the protected resource URL this metadata describes.
	Resource string `json:"resource"`
	// AuthorizationServers lists issuer URLs for authorization servers that can issue tokens for Resource.
	AuthorizationServers []string `json:"authorization_servers,omitempty"`
	// ScopesSupported enumerates scope values the resource accepts.
	ScopesSupported []string `json:"scopes_supported,omitempty"`
	// BearerMethodsSupported lists acceptable ways to present bearer tokens at the resource.
	BearerMethodsSupported []string `json:"bearer_methods_supported,omitempty"`
}

// AuthServerMetadata carries a subset of RFC 8414 fields.
type AuthServerMetadata struct {
	// Issuer is the authorization server's issuer identifier URL.
	Issuer string `json:"issuer"`
	// AuthorizationEndpoint is the URL for the authorization endpoint (browser redirect).
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	// TokenEndpoint is the URL for the token endpoint (code exchange, refresh).
	TokenEndpoint string `json:"token_endpoint"`
	// RegistrationEndpoint is the RFC 7591 dynamic registration endpoint URL, if advertised.
	RegistrationEndpoint string `json:"registration_endpoint,omitempty"`
	// TokenEndpointAuthMethodsSupported lists token_endpoint_auth_methods_supported from metadata (e.g. client_secret_basic).
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported,omitempty"`
	// ScopesSupported lists scope values the authorization server supports.
	ScopesSupported []string `json:"scopes_supported,omitempty"`
}
