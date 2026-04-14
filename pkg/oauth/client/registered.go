package client

// RegisteredApp holds OAuth client credentials for a [ServiceKey], from DCR (RFC 7591) or manual [RegistrationStore.Put].
type RegisteredApp struct {
	// ClientID is the OAuth 2.0 client identifier issued by the authorization server.
	ClientID string
	// ClientSecret is the confidential client secret, if any; public clients leave this empty.
	ClientSecret string
	// TokenEndpointAuthMethod is the registered method (e.g. client_secret_basic); from DCR when present,
	// and may be empty when credentials were inserted manually.
	TokenEndpointAuthMethod string
	// ClientSecretExpiresAtUnix is the AS-reported client_secret_expires_at (Unix seconds), or zero if unknown/not returned.
	ClientSecretExpiresAtUnix int64 `json:"-"`
}
