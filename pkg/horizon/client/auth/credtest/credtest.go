// Package credtest provides bare-bones [auth.Credential] values for horizon tests.
package credtest

import "go.rtnl.ai/endeavor/pkg/horizon/client/auth"

var _ auth.Credential = (*TestCredential)(nil)

// TestCredential is a minimal auth.Credential for horizon package tests.
type TestCredential struct {
	typ          auth.AuthType
	apiKey       string
	organization string
	project      string
	token        string
	username     string
	password     string
	clientID     string
	clientSecret string
	refreshToken string
}

// Type returns the credential auth type.
func (c *TestCredential) Type() auth.AuthType {
	if c == nil {
		return auth.AuthTypeUnknown
	}
	return c.typ
}

// APIKey returns test credentials for API key auth.
func APIKey(apiKey string) *TestCredential {
	return &TestCredential{typ: auth.AuthTypeAPIKey, apiKey: apiKey}
}

// Token returns test credentials for bearer token auth.
func Token(token string) *TestCredential {
	return &TestCredential{typ: auth.AuthTypeToken, token: token}
}

// Basic returns test credentials for HTTP basic auth.
func Basic(username, password string) *TestCredential {
	return &TestCredential{typ: auth.AuthTypeBasic, username: username, password: password}
}

// OAuth2Client returns test credentials for OAuth2 client credentials.
func OAuth2Client(clientID, clientSecret string) *TestCredential {
	return &TestCredential{typ: auth.AuthTypeOAuth2Client, clientID: clientID, clientSecret: clientSecret}
}

// OAuth2Refresh returns test credentials for OAuth2 refresh token auth.
func OAuth2Refresh(refreshToken string) *TestCredential {
	return &TestCredential{typ: auth.AuthTypeOAuth2Refresh, refreshToken: refreshToken}
}

// OpenAIOrganization returns test credentials for OpenAI organization/project auth.
func OpenAIOrganization(apiKey, organization, project string) *TestCredential {
	return &TestCredential{
		typ:          auth.AuthTypeOpenAIOrganization,
		apiKey:       apiKey,
		organization: organization,
		project:      project,
	}
}

func (c *TestCredential) APIKey() (string, error) {
	if c == nil {
		return "", nil
	}
	return c.apiKey, nil
}

func (c *TestCredential) Token() (string, error) {
	if c == nil {
		return "", nil
	}
	return c.token, nil
}

func (c *TestCredential) Basic() (username, password string, err error) {
	if c == nil {
		return "", "", nil
	}
	return c.username, c.password, nil
}

func (c *TestCredential) OAuth2Client() (clientID, clientSecret string, err error) {
	if c == nil {
		return "", "", nil
	}
	return c.clientID, c.clientSecret, nil
}

func (c *TestCredential) OAuth2Refresh() (string, error) {
	if c == nil {
		return "", nil
	}
	return c.refreshToken, nil
}

func (c *TestCredential) OpenAIOrganization() (apiKey, organization, project string, err error) {
	if c == nil {
		return "", "", "", nil
	}
	return c.apiKey, c.organization, c.project, nil
}
