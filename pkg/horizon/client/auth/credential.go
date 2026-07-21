package auth

// Credential is the common interface for client credential payloads.
type Credential interface {
	// Returns the type of authentication credential.
	Type() Type
	// Validates the credential.
	Validate() error

	// --- Accessors ---

	// Returns true if no authentication is required.
	None() bool
	// Returns the API key if the type is TypeAPIKey.
	APIKey() (string, error)
	// Returns the token if the type is TypeToken.
	Token() (string, error)
	// Returns the basic authentication credentials if the type is TypeBasic.
	Basic() (username, password string, err error)
	// Returns the OAuth 2.0 client credentials if the type is TypeOAuth2Client.
	OAuth2Client() (clientID, clientSecret string, err error)
	// Returns the OAuth 2.0 refresh token if the type is TypeOAuth2Refresh.
	OAuth2Refresh() (string, error)
	// Returns the OpenAI organization credentials if the type is TypeOpenAIOrganization.
	OpenAIOrganization() (apiKey, organization, project string, err error)

	// TODO: specify workload identity provider credentials.
}
