package client

import (
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/ulid"
)

// providerCacheKey identifies a cached provider client without comparing credential pointers.
type providerCacheKey struct {
	ID                ulid.ULID
	APIType           types.APIType
	ProviderType      types.ProviderType
	InferenceEndpoint string
	CatalogEndpoint   string
	DefaultModel      string
	CredentialType    auth.Type
	Credential        string
}

func providerCacheKeyFrom(conf config.Provider) (providerCacheKey, error) {
	credValue, err := credentialFingerprint(conf.Credentials)
	if err != nil {
		return providerCacheKey{}, err
	}

	return providerCacheKey{
		ID:                conf.ID,
		APIType:           conf.APIType,
		ProviderType:      conf.ProviderType,
		InferenceEndpoint: conf.InferenceEndpoint,
		CatalogEndpoint:   conf.CatalogEndpoint,
		DefaultModel:      conf.DefaultModel,
		CredentialType:    conf.Credentials.Type(),
		Credential:        credValue,
	}, nil
}

// credentialFingerprint returns a stable credential identity for cache keys.
func credentialFingerprint(c auth.Credential) (string, error) {
	if c == nil {
		return "", errors.ErrInvalidCredentials
	}

	switch c.Type() {
	case auth.TypeNone:
		return "", nil
	case auth.TypeAPIKey:
		key, ok := c.(auth.APIKey)
		if !ok {
			return "", errors.ErrInvalidCredentials
		}
		return key.APIKey()
	case auth.TypeToken:
		token, ok := c.(auth.Token)
		if !ok {
			return "", errors.ErrInvalidCredentials
		}
		return token.Token()
	case auth.TypeBasic:
		basic, ok := c.(auth.Basic)
		if !ok {
			return "", errors.ErrInvalidCredentials
		}
		username, password, err := basic.Basic()
		if err != nil {
			return "", err
		}
		return strings.Join([]string{username, password}, "\x00"), nil
	case auth.TypeOAuth2Client:
		oauth, ok := c.(auth.OAuth2Client)
		if !ok {
			return "", errors.ErrInvalidCredentials
		}
		clientID, clientSecret, err := oauth.OAuth2Client()
		if err != nil {
			return "", err
		}
		return strings.Join([]string{clientID, clientSecret}, "\x00"), nil
	case auth.TypeOAuth2Refresh:
		refresh, ok := c.(auth.OAuth2Refresh)
		if !ok {
			return "", errors.ErrInvalidCredentials
		}
		return refresh.OAuth2Refresh()
	case auth.TypeOpenAIOrganization:
		org, ok := c.(auth.OpenAIOrganization)
		if !ok {
			return "", errors.ErrInvalidCredentials
		}
		apiKey, organization, project, err := org.OpenAIOrganization()
		if err != nil {
			return "", err
		}
		return strings.Join([]string{apiKey, organization, project}, "\x00"), nil
	default:
		return "", fmt.Errorf("%w: unsupported credential type %q", errors.ErrInvalidCredentials, c.Type())
	}
}
