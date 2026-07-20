package auth

// Credential is the common interface for client credential payloads.
type Credential interface {
	Type() AuthType
	APIKey() (string, error)
	Token() (string, error)
	Basic() (username, password string, err error)
	OAuth2Client() (clientID, clientSecret string, err error)
	OAuth2Refresh() (string, error)
	OpenAIOrganization() (apiKey, organization, project string, err error)
	// TODO: specify workload identity provider credentials.
}
